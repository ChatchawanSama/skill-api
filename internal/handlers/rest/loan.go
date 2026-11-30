package rest

import (
	"net/http"

	"github.com/fusic/skill-api/internal/dto"
	"github.com/fusic/skill-api/internal/entities"
	"github.com/fusic/skill-api/internal/services"
	"github.com/labstack/echo/v4"
)

type LoanHandler interface {
	Apply(c echo.Context) error
	GetByID(c echo.Context) error
	GetAll(c echo.Context) error
}

type loanHandler struct {
	loanSrv services.LoanService
}

func NewLoanHandler(loanSrv services.LoanService) LoanHandler {
	return &loanHandler{loanSrv}
}

func (h *loanHandler) Apply(c echo.Context) error {
	var req dto.ApplyLoanRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request body",
			"reason":  err.Error(),
		})
	}

	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request body",
			"reason":  err.Error(),
		})
	}

	applyLoanReq := entities.ApplyLoanRequest{
		FullName:      req.FullName,
		MonthlyIncome: req.MonthlyIncome,
		LoanAmount:    req.LoanAmount,
		LoanPurpose:   req.LoanPurpose,
		Age:           req.Age,
		PhoneNumber:   req.PhoneNumber,
		Email:         req.Email,
	}

	loanRes, err := h.loanSrv.Apply(applyLoanReq)
	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"message": "Loan apply fail!",
			"reason":  err.Error(),
		})
	}
	return c.JSON(http.StatusOK, loanRes)
}

func (h *loanHandler) GetByID(c echo.Context) error {
	applicationId := c.Param("applicationId")
	loanAppRes, err := h.loanSrv.GetByID(applicationId)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"message": "Loan application not found",
			"reason":  "applicationId not found: " + applicationId,
		})
	}

	response := dto.LoanApplicationResponse{
		ApplicationID: loanAppRes.ApplicationID,
		FullName: loanAppRes.FullName,
		MonthlyIncome: loanAppRes.MonthlyIncome,
		LoanAmount: loanAppRes.LoanAmount,
		LoanPurpose: loanAppRes.LoanPurpose,
		Age: loanAppRes.Age,
		PhoneNumber: loanAppRes.PhoneNumber,
		Email: loanAppRes.Email,
		Eligible: loanAppRes.Eligible,
		Reason: loanAppRes.Reason,
		Timestamp: loanAppRes.Timestamp,
	}

	return c.JSON(http.StatusOK, response)
}

func (h *loanHandler) GetAll(c echo.Context) (err error) {
	query := dto.ListLoansQuery{Page: 1, Limit: 10}

	if err = c.Bind(&query); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid query",
			"reason":  err.Error(),
		})
	}

	if err = c.Validate(&query); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "invalid query",
			"reason":  err.Error(),
		})
	}

	queryReq := entities.ListLoansQueryRequest{
		Page: query.Page,
		Limit: query.Limit,
		Eligible: query.Eligible,
		Purpose: query.Purpose,
	}

	loanRes, err := h.loanSrv.GetAll(queryReq)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}

	response := dto.ListLoansResponse{
		Applications: loanRes.Applications,
		Page: loanRes.Page,
		TotalPages: loanRes.TotalPages,
	}

	return c.JSON(http.StatusOK, response)
}

// TODO: implement. Bind models.ApplyLoanRequest, validate, call h.svc.Apply.
// Success: 200 + ApplyLoanResponse. Bad request: 400 + {message:"Invalid request body", reason:...}.

// TODO: implement. Read :applicationId, call h.svc.GetByID.
// Success: 200 + LoanApplication. Not found: 404 + {message:"Loan application not found", reason:...}.

// TODO: implement. Bind query (page, limit, eligible, purpose), call h.svc.List.
// Success: 200 + ListLoansResponse.
