//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/suljis/fin/db/migrations"
	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/currencies"
	currencypg "github.com/suljis/fin/internal/modules/currencies/postgres"
	"github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/projects"
	projectpg "github.com/suljis/fin/internal/modules/projects/postgres"
	projectweb "github.com/suljis/fin/internal/modules/projects/web"
	"github.com/suljis/fin/internal/pagination"
	tx "github.com/suljis/fin/internal/transaction/postgres"
)

func TestProjectsPersistAdvisoryBudgetsAndLiveLedgerLinks(t *testing.T) {
	ctx := context.Background()
	container, e := postgrescontainer.Run(
		ctx,
		"postgres:18",
		postgrescontainer.WithDatabase("fin"),
		postgrescontainer.WithUsername("postgres"),
		postgrescontainer.WithPassword("postgres"),
		postgrescontainer.BasicWaitStrategies(),
	)
	if e != nil {
		t.Fatalf("start PostgreSQL: %v", e)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })
	dsn, e := container.ConnectionString(ctx, "sslmode=disable")
	if e != nil {
		t.Fatal(e)
	}
	source, e := iofs.New(migrations.Files, ".")
	if e != nil {
		t.Fatal(e)
	}
	migrator, e := migrate.NewWithSourceInstance("iofs", source, dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _, _ = migrator.Close() })
	if e = migrator.Up(); e != nil {
		t.Fatal(e)
	}
	pool, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(pool.Close)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	u, other := uuid.New(), uuid.New()
	for _, user := range []uuid.UUID{u, other} {
		exec(
			`INSERT INTO identity.users(id,email,password_hash) VALUES($1,$2,'test')`,
			user,
			user.String()+"@example.com",
		)
	}
	account, eur, foreign := uuid.New(), uuid.New(), uuid.New()
	for _, a := range []struct {
		id, user uuid.UUID
		code     string
	}{{account, u, "USD"}, {eur, u, "EUR"}, {foreign, other, "USD"}} {
		exec(
			`INSERT INTO accounts(id,user_id,name,currency_id,opening_balance_at) SELECT $1,$2,$3,id,'2026-01-01' FROM currencies WHERE code=$4`,
			a.id,
			a.user,
			a.code+" savings",
			a.code,
		)
	}
	category := uuid.New()
	exec(
		`INSERT INTO categories(id,user_id,name,type) VALUES($1,$2,'Project','expense')`,
		category,
		u,
	)
	purchase, funding, foreignTx, eurTx := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(
		`INSERT INTO transactions(id,user_id,account_id,category_id,type,amount_cents,occurred_at,description) VALUES($1,$2,$3,$4,'expense',15000,'2026-09-01','Graphics card')`,
		purchase,
		u,
		account,
		category,
	)
	exec(
		`INSERT INTO categories(id,user_id,name,type) VALUES($1,$2,'Savings','income')`,
		uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		u,
	)
	exec(
		`INSERT INTO transactions(id,user_id,account_id,category_id,type,amount_cents,occurred_at,description) VALUES($1,$2,$3,'11111111-1111-1111-1111-111111111111','income',20000,'2026-09-01','PC savings')`,
		funding,
		u,
		account,
	)
	exec(
		`INSERT INTO transactions(id,user_id,account_id,category_id,type,amount_cents,occurred_at) VALUES($1,$2,$3,$4,'expense',1000,'2026-09-01')`,
		eurTx,
		u,
		eur,
		category,
	)
	foreignCategory := uuid.New()
	exec(
		`INSERT INTO categories(id,user_id,name,type) VALUES($1,$2,'Other','expense')`,
		foreignCategory,
		other,
	)
	exec(
		`INSERT INTO transactions(id,user_id,account_id,category_id,type,amount_cents,occurred_at) VALUES($1,$2,$3,$4,'expense',1000,'2026-09-01')`,
		foreignTx,
		other,
		foreign,
		foreignCategory,
	)
	repo := projectpg.NewRepository(pool)
	cr := currencypg.NewRepository(pool)
	cq := currencies.NewQueries(cr, cr)
	commands := projects.NewCommands(
		repo,
		cq,
		id.GeneratorFunc(uuid.New),
		clock.SourceFunc(func() time.Time { return time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC) }),
	)
	queries := projects.NewQueries(repo)
	p, e := commands.Create(
		ctx,
		u,
		projects.Input{Name: "PC", CurrencyCode: "USD", Budget: "100", MarginAbove: "10"},
	)
	if e != nil {
		t.Fatal(e)
	}
	item := uuid.New()
	if e = repo.SaveItem(
		ctx,
		projects.Item{
			ID:         item,
			UserID:     u,
			ProjectID:  p,
			Name:       "GPU",
			PriceCents: 15000,
			CreatedAt:  time.Now(),
		},
		true,
	); e != nil {
		t.Fatal(e)
	}
	if e = commands.Link(ctx, u, p, purchase, projects.Purchase); e != nil {
		t.Fatal(e)
	}
	if e = commands.Link(ctx, u, p, funding, projects.Contribution); e != nil {
		t.Fatal(e)
	}
	v, e := queries.Get(ctx, u, p)
	if e != nil || v.PlannedCents != 15000 || v.BalanceCents() != 5000 || len(v.Guidance()) != 2 {
		t.Fatalf("advisory position: %+v %v", v, e)
	}
	for _, id := range []uuid.UUID{eurTx, foreignTx} {
		if e = commands.Link(
			ctx,
			u,
			p,
			id,
			projects.Purchase,
		); !errors.Is(
			e,
			projects.ErrInvalidTransaction,
		) {
			t.Fatalf("invalid currency/owner link: %v", e)
		}
	}
	if e = commands.Link(
		ctx,
		u,
		p,
		purchase,
		projects.Purchase,
	); !errors.Is(
		e,
		projects.ErrConflict,
	) {
		t.Fatalf("duplicate link: %v", e)
	}
	if _, e = queries.Get(ctx, other, p); !errors.Is(e, projects.ErrNotFound) {
		t.Fatalf("foreign read: %v", e)
	}
	if e = commands.DeleteItem(ctx, other, p, item); !errors.Is(e, projects.ErrNotFound) {
		t.Fatalf("foreign delete: %v", e)
	}
	// Composite foreign keys reject ownership violations even below the service boundary.
	e = repo.SaveItem(
		ctx,
		projects.Item{
			ID:         uuid.New(),
			UserID:     other,
			ProjectID:  p,
			Name:       "Bad",
			PriceCents: 1,
			CreatedAt:  time.Now(),
		},
		true,
	)
	if !errors.Is(e, projects.ErrNotFound) {
		t.Fatalf("missing ownership constraint: %v", e)
	}
	manager := tx.NewManager(pool)
	rollback := errors.New("rollback")
	e = manager.WithinTransaction(ctx, func(tc context.Context) error {
		if err := commands.Unlink(tc, u, p, purchase); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(e, rollback) {
		t.Fatal(e)
	}
	v, e = queries.Get(ctx, u, p)
	if e != nil || v.SpentCents != 15000 {
		t.Fatal("transaction context did not roll back")
	}
	exec(`UPDATE transactions SET amount_cents=12000 WHERE id=$1`, purchase)
	v, e = queries.Get(ctx, u, p)
	if e != nil || v.SpentCents != 12000 {
		t.Fatalf("ledger edit not reflected: %+v %v", v, e)
	}
	exec(`UPDATE transactions SET account_id=$2 WHERE id=$1`, purchase, eur)
	v, e = queries.Get(ctx, u, p)
	if e != nil || v.SpentCents != 0 || v.ExcludedCount != 1 {
		t.Fatalf("cross currency edit: %+v %v", v, e)
	}
	activity, e := queries.Activity(ctx, u, p, pagination.New(1, 10))
	if e != nil || len(activity.Items) != 2 {
		t.Fatalf("excluded link is not inspectable: %+v %v", activity, e)
	}
	exec(`UPDATE transactions SET account_id=$2,deleted_at=now() WHERE id=$1`, purchase, account)
	v, e = queries.Get(ctx, u, p)
	if e != nil || v.SpentCents != 0 || v.ExcludedCount != 0 {
		t.Fatalf("deleted transaction still counted: %+v %v", v, e)
	}
	// Normal HTML forms exercise the actual delivery, commands, and SQL together.
	mux := http.NewServeMux()
	projectweb.NewHandler(commands, queries, cq).RegisterRoutes(mux)
	post := func(path string, values url.Values) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(values.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r = r.WithContext(identity.WithPrincipal(ctx, identity.Principal{UserID: u}))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	base := "/projects/" + p.String()
	w := post(base+"/items", url.Values{"item_name": {"Case"}, "price": {"25.25"}})
	if w.Code != 303 {
		t.Fatalf("item form: %d %s", w.Code, w.Body.String())
	}
	w = post(base+"/items", url.Values{"item_name": {"Keep this"}, "price": {"bad"}})
	if w.Code != 422 || !strings.Contains(w.Body.String(), "Keep this") {
		t.Fatalf("invalid form lost state: %d", w.Code)
	}
	w = post(base+"/links/"+funding.String()+"/delete", nil)
	if w.Code != 303 {
		t.Fatalf("unlink: %d", w.Code)
	}
	v, e = queries.Get(ctx, u, p)
	if e != nil || v.FundedCents != 0 {
		t.Fatal("unlink failed")
	}
	if e = commands.Delete(ctx, u, p); e != nil {
		t.Fatal(e)
	}
	var count int
	if e = pool.QueryRow(ctx, `SELECT count(*) FROM transactions WHERE id=$1`, funding).
		Scan(&count); e != nil ||
		count != 1 {
		t.Fatal("project deletion changed ledger")
	}
	// The down migration remains usable after the complete schema has been exercised.
	if e = migrator.Steps(-1); e != nil {
		t.Fatal(e)
	}
}
