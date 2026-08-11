package handlers

import "encoding/json"

// overviewChartData is trusted, synthetic fixture data for the Overview projection.
var overviewChartData = json.RawMessage(`{
  "1m":{"title":"Financial position during May 2025","description":"Financial position during May 2025 rises to €42,580 using synthetic data.","points":[{"date":"2025-05-01","value":3800000},{"date":"2025-05-08","value":4019150},{"date":"2025-05-15","value":3997235,"milestone":true,"direction":"negative"},{"date":"2025-05-22","value":4209811},{"date":"2025-05-31","value":4258024,"milestone":true,"direction":"positive"}]},
  "3m":{"title":"Financial position over three months","description":"Financial position over three months rises to €42,580 using synthetic data.","points":[{"date":"2025-03-01","value":3650000},{"date":"2025-03-23","value":3837084},{"date":"2025-04-15","value":3936863},{"date":"2025-05-08","value":4120829},{"date":"2025-05-31","value":4258024}]},
  "6m":{"title":"Financial position over six months","description":"Financial position over six months rises to €42,580 using synthetic data.","points":[{"date":"2024-12-01","value":3425236},{"date":"2025-01-15","value":3580858},{"date":"2025-03-01","value":3845836},{"date":"2025-04-15","value":3984634},{"date":"2025-05-31","value":4258024}]},
  "ytd":{"title":"Financial position year to date","description":"Financial position year to date rises to €42,580 using synthetic data.","points":[{"date":"2025-01-01","value":3200000},{"date":"2025-02-12","value":3639566},{"date":"2025-03-27","value":3930905},{"date":"2025-05-09","value":4104687},{"date":"2025-05-31","value":4258024}]},
  "1y":{"title":"Financial position over one year","description":"Financial position over one year rises to €42,580 using synthetic data.","points":[{"date":"2024-06-01","value":3000000},{"date":"2024-09-01","value":3259874},{"date":"2024-12-01","value":3626059},{"date":"2025-03-01","value":3850495},{"date":"2025-05-31","value":4258024}]}
}`)
