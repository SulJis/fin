package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	app_account "github.com/suljis/fin/internal/application/account"
	"github.com/suljis/fin/internal/delivery/http/api"
	httpview "github.com/suljis/fin/internal/delivery/http/view"
	domainaccount "github.com/suljis/fin/internal/domain/account"
	domaincurrency "github.com/suljis/fin/internal/domain/currency"
	query_account "github.com/suljis/fin/internal/query/account"
	"github.com/suljis/fin/internal/query/readmodel"
)

type AccountsHandler struct {
	commandHandler *app_account.CommandHandler
	queryHandler   *query_account.QueryHandler
}

type CreateAccountRequest struct {
	Name         string `json:"name"          example:"Cash wallet"`
	CurrencyCode string `json:"currency_code" example:"USD"`
}

const (
	accountInvalidRequestBodyCode   = "INVALID_REQUEST_BODY"
	accountInvalidRequestBodyType   = "https://api.fin/errors/invalid-request-body"
	accountInvalidRequestBodyTitle  = "Invalid request body"
	accountInvalidRequestBodyDetail = "Request body must be valid JSON."

	accountInvalidCurrencyCodeCode   = "INVALID_CURRENCY_CODE"
	accountInvalidCurrencyCodeType   = "https://api.fin/errors/invalid-currency-code"
	accountInvalidCurrencyCodeTitle  = "Invalid currency code"
	accountInvalidCurrencyCodeDetail = "currency_code must be a non-empty string."

	accountInvalidAccountCode  = "INVALID_ACCOUNT"
	accountInvalidAccountType  = "https://api.fin/errors/invalid-account"
	accountInvalidAccountTitle = "Invalid account"

	accountCreateFailedCode  = "ACCOUNT_CREATE_FAILED"
	accountCreateFailedType  = "https://api.fin/errors/account-create-failed"
	accountCreateFailedTitle = "Account creation failed"

	accountUpdateFailedCode  = "ACCOUNT_UPDATE_FAILED"
	accountUpdateFailedType  = "https://api.fin/errors/account-update-failed"
	accountUpdateFailedTitle = "Account update failed"

	accountNotFoundCode   = "ACCOUNT_NOT_FOUND"
	accountNotFoundType   = "https://api.fin/errors/account-not-found"
	accountNotFoundTitle  = "Account not found"
	accountNotFoundDetail = "The requested account could not be found."

	accountGetFailedCode   = "ACCOUNT_GET_FAILED"
	accountGetFailedType   = "https://api.fin/errors/account-get-failed"
	accountGetFailedTitle  = "Account retrieval failed"
	accountGetFailedDetail = "An error occurred while retrieving the account."
)

var (
	problemInvalidRequestBody = api.Problem{
		Status: http.StatusBadRequest,
		Code:   accountInvalidRequestBodyCode,
		Type:   accountInvalidRequestBodyType,
		Title:  accountInvalidRequestBodyTitle,
		Detail: accountInvalidRequestBodyDetail,
	}
	problemInvalidCurrencyCode = api.Problem{
		Status: http.StatusBadRequest,
		Code:   accountInvalidCurrencyCodeCode,
		Type:   accountInvalidCurrencyCodeType,
		Title:  accountInvalidCurrencyCodeTitle,
		Detail: accountInvalidCurrencyCodeDetail,
	}
	problemInvalidAccount = api.Problem{
		Status: http.StatusBadRequest,
		Code:   accountInvalidAccountCode,
		Type:   accountInvalidAccountType,
		Title:  accountInvalidAccountTitle,
	}
	problemAccountCreateFailed = api.Problem{
		Status: http.StatusInternalServerError,
		Code:   accountCreateFailedCode,
		Type:   accountCreateFailedType,
		Title:  accountCreateFailedTitle,
	}
	problemAccountNotFound = api.Problem{
		Status: http.StatusNotFound,
		Code:   accountNotFoundCode,
		Type:   accountNotFoundType,
		Title:  accountNotFoundTitle,
		Detail: accountNotFoundDetail,
	}
	problemAccountGetFailed = api.Problem{
		Status: http.StatusInternalServerError,
		Code:   accountGetFailedCode,
		Type:   accountGetFailedType,
		Title:  accountGetFailedTitle,
		Detail: accountGetFailedDetail,
	}
	problemAccountUpdateFailed = api.Problem{
		Status: http.StatusInternalServerError,
		Code:   accountUpdateFailedCode,
		Type:   accountUpdateFailedType,
		Title:  accountUpdateFailedTitle,
	}
	problemAccountDeleteFailed = api.Problem{
		Status: http.StatusInternalServerError,
		Code:   "ACCOUNT_DELETE_FAILED",
		Type:   "https://api.fin/errors/account-delete-failed",
		Title:  "Account deletion failed",
	}
)

type AccountDependencies interface {
	AccountCommandHandler() *app_account.CommandHandler
	AccountQueryHandler() *query_account.QueryHandler
}

func NewAccountsHandler(dependencies AccountDependencies) *AccountsHandler {
	return &AccountsHandler{
		commandHandler: dependencies.AccountCommandHandler(),
		queryHandler:   dependencies.AccountQueryHandler(),
	}
}

// HandleCreateAccount creates an account from a JSON request body.
//
// @Summary      Create account
// @Description  Creates a new account with a display name and currency code.
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        request body CreateAccountRequest true "Create account payload"
// @Success      201  {object}  view.Account  "Account created successfully"
// @Failure      400  {object}  api.Problem            "Invalid request payload"
// @Failure      500  {object}  api.Problem            "Error message"
// @Router       /accounts [post]
func (h *AccountsHandler) HandleCreateAccount() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var request CreateAccountRequest
		if err := decoder.Decode(&request); err != nil {
			api.WriteErr(r.Context(), w, problemInvalidRequestBody)
			return
		}

		request.CurrencyCode = strings.TrimSpace(request.CurrencyCode)
		if request.CurrencyCode == "" {
			api.WriteErr(r.Context(), w, problemInvalidCurrencyCode)
			return
		}

		cmd := app_account.CreateAccountCommand{
			Name:         request.Name,
			CurrencyCode: request.CurrencyCode,
		}
		result, err := h.commandHandler.CreateAccount(r.Context(), cmd)
		if err != nil {
			if errors.Is(err, domainaccount.ErrInvalidAccount) {
				p := problemInvalidAccount
				p.Detail = err.Error()
				api.WriteErr(r.Context(), w, p)
				return
			}
			if errors.Is(err, domaincurrency.ErrCurrencyNotFound) {
				p := problemInvalidCurrencyCode
				p.Detail = err.Error()
				api.WriteErr(r.Context(), w, p)
				return
			}

			p := problemAccountCreateFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}

		account, err := h.queryHandler.GetAccountByUUID(
			r.Context(),
			query_account.GetAccountQuery{UUID: result.AccountUUID},
		)
		if err != nil {
			p := problemAccountGetFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}

		w.Header().Set("Location", "/v1/accounts/"+result.AccountUUID.String())
		api.Created(r.Context(), w, httpview.AccountFromReadModel(account))
	}
}

// HandleList returns a paginated list of accounts.
//
// @Summary      List accounts
// @Description  Returns a paginated list of accounts.
// @Tags         accounts
// @Produce      json
// @Param        page query int false "Page number" minimum(1)
// @Param        page_size query int false "Items per page" minimum(1)
// @Success      200  {object}  view.AccountList  "Accounts retrieved successfully"
// @Failure      500  {object}  api.Problem            "Error message"
// @Router       /accounts [get]
func (h *AccountsHandler) HandleList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := api.ParsePaginationQueryParams(r)
		accountList, err := h.queryHandler.ListAccounts(
			r.Context(),
			query_account.ListAccountsQuery{Page: page, PageSize: pageSize},
		)
		if err != nil {
			p := problemAccountGetFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}
		response := httpview.AccountListFromReadModel(accountList)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			api.WriteErr(r.Context(), w, problemAccountGetFailed)
		}
	}
}

// HandleGetByUUID returns an account by UUID.
//
// @Summary      Get account by UUID
// @Description  Returns a single account by UUID.
// @Tags         accounts
// @Produce      json
// @Param        uuid path string true "Account UUID" format(uuid)
// @Success      200  {object}  view.Account  "Account retrieved successfully"
// @Failure      400  {object}  api.Problem            "Invalid UUID"
// @Failure      404  {object}  api.Problem            "Account not found"
// @Failure      500  {object}  api.Problem            "Error message"
// @Router       /accounts/{uuid} [get]
func (h *AccountsHandler) HandleGetByUUID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuidStr := r.PathValue("uuid")
		uuid, err := uuid.Parse(uuidStr)
		if err != nil {
			p := problemInvalidAccount
			p.Detail = "uuid must be a valid UUID."
			api.WriteErr(r.Context(), w, p)
			return
		}
		account, err := h.queryHandler.GetAccountByUUID(
			r.Context(),
			query_account.GetAccountQuery{UUID: uuid},
		)
		if err != nil {
			if errors.Is(err, readmodel.RecordNotFound) {
				api.WriteErr(r.Context(), w, problemAccountNotFound)
				return
			}
			p := problemAccountGetFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}
		response := httpview.AccountFromReadModel(account)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			api.WriteErr(r.Context(), w, problemAccountGetFailed)
		}
	}
}

type UpdateAccountRequest struct {
	Name string `json:"name" example:"Emergency fund"`
}

// HandleUpdate updates an account by UUID.
//
// @Summary      Update account
// @Description  Updates an account display name.
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        uuid path string true "Account UUID" format(uuid)
// @Param        request body UpdateAccountRequest true "Update account payload"
// @Success      204  "Account updated successfully"
// @Failure      400  {object}  api.Problem  "Invalid UUID or request payload"
// @Failure      404  {object}  api.Problem  "Account not found"
// @Failure      500  {object}  api.Problem  "Error message"
// @Router       /accounts/{uuid} [patch]
func (h *AccountsHandler) HandleUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuidStr := r.PathValue("uuid")
		accountUUID, err := uuid.Parse(uuidStr)
		if err != nil {
			p := problemInvalidAccount
			p.Detail = "uuid must be a valid UUID."
			api.WriteErr(r.Context(), w, p)
			return
		}

		request, err := api.DecodeRequstBody[UpdateAccountRequest](r)
		if err != nil {
			api.WriteErr(r.Context(), w, problemInvalidRequestBody)
			return
		}

		cmd := app_account.UpdateAccountCommand{
			AccountUUID: accountUUID,
			Name:        request.Name,
		}
		err = h.commandHandler.UpdateAccount(r.Context(), cmd)
		if err != nil {
			if errors.Is(err, domainaccount.ErrAccountNotFound) {
				api.WriteErr(r.Context(), w, problemAccountNotFound)
				return
			}
			if errors.Is(err, domainaccount.ErrInvalidAccount) {
				p := problemInvalidAccount
				p.Detail = err.Error()
				api.WriteErr(r.Context(), w, p)
				return
			}

			p := problemAccountUpdateFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}

		api.NoContent(r.Context(), w)
	}
}

// HandleArchive archives an account by UUID.
//
// @Summary      Archive account
// @Description  Archives an account.
// @Tags         accounts
// @Produce      json
// @Param        uuid path string true "Account UUID" format(uuid)
// @Success      204  "Account archived successfully"
// @Failure      400  {object}  api.Problem  "Invalid UUID"
// @Failure      404  {object}  api.Problem  "Account not found"
// @Failure      500  {object}  api.Problem  "Error message"
// @Router       /accounts/{uuid}/archive [post]
func (h *AccountsHandler) HandleArchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accountUUID, ok := api.ParseUUIDParam(r, "uuid")
		if !ok {
			p := problemInvalidAccount
			p.Detail = "uuid must be a valid UUID."
			api.WriteErr(r.Context(), w, p)
			return
		}

		cmd := app_account.ArchiveAccountCommand{
			AccountUUID: accountUUID,
		}
		err := h.commandHandler.ArchiveAccount(r.Context(), cmd)
		if err != nil {
			if errors.Is(err, domainaccount.ErrAccountNotFound) {
				api.WriteErr(r.Context(), w, problemAccountNotFound)
				return
			}
			if errors.Is(err, domainaccount.ErrInvalidAccount) {
				p := problemInvalidAccount
				p.Detail = err.Error()
				api.WriteErr(r.Context(), w, p)
				return
			}

			p := problemAccountUpdateFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}

		api.NoContent(r.Context(), w)
	}
}

// HandleUnarchive unarchives an account by UUID.
//
// @Summary      Unarchive account
// @Description  Restores an archived account.
// @Tags         accounts
// @Produce      json
// @Param        uuid path string true "Account UUID" format(uuid)
// @Success      204  "Account unarchived successfully"
// @Failure      400  {object}  api.Problem  "Invalid UUID"
// @Failure      404  {object}  api.Problem  "Account not found"
// @Failure      500  {object}  api.Problem  "Error message"
// @Router       /accounts/{uuid}/unarchive [post]
func (h *AccountsHandler) HandleUnarchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accountUUID, ok := api.ParseUUIDParam(r, "uuid")
		if !ok {
			p := problemInvalidAccount
			p.Detail = "uuid must be a valid UUID."
			api.WriteErr(r.Context(), w, p)
			return
		}

		cmd := app_account.UnarchiveAccountCommand{
			AccountUUID: accountUUID,
		}
		err := h.commandHandler.UnarchiveAccount(r.Context(), cmd)
		if err != nil {
			if errors.Is(err, domainaccount.ErrAccountNotFound) {
				api.WriteErr(r.Context(), w, problemAccountNotFound)
				return
			}
			if errors.Is(err, domainaccount.ErrInvalidAccount) {
				p := problemInvalidAccount
				p.Detail = err.Error()
				api.WriteErr(r.Context(), w, p)
				return
			}

			p := problemAccountUpdateFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}

		api.NoContent(r.Context(), w)
	}
}

// HandleDelete deletes an account by UUID.
//
// @Summary      Delete account
// @Description  Deletes an account.
// @Tags         accounts
// @Produce      json
// @Param        uuid path string true "Account UUID" format(uuid)
// @Success      204  "Account deleted successfully"
// @Failure      400  {object}  api.Problem  "Invalid UUID"
// @Failure      404  {object}  api.Problem  "Account not found"
// @Failure      500  {object}  api.Problem  "Error message"
// @Router       /accounts/{uuid} [delete]
func (h *AccountsHandler) HandleDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accountUUID, ok := api.ParseUUIDParam(r, "uuid")
		if !ok {
			p := problemInvalidAccount
			p.Detail = "uuid must be a valid UUID."
			api.WriteErr(r.Context(), w, p)
			return
		}

		cmd := app_account.DeleteAccountCommand{
			AccountUUID: accountUUID,
		}
		err := h.commandHandler.DeleteAccount(r.Context(), cmd)
		if err != nil {
			if errors.Is(err, domainaccount.ErrAccountNotFound) {
				api.WriteErr(r.Context(), w, problemAccountNotFound)
				return
			}

			p := problemAccountDeleteFailed
			p.Detail = err.Error()
			api.WriteErr(r.Context(), w, p)
			return
		}

		api.NoContent(r.Context(), w)
	}
}
