package rest

import (
	"fmt"
	"net/http"

	"github.com/fusic/skill-api/internal/models"
	"github.com/fusic/skill-api/internal/services"
	"github.com/labstack/echo/v4"
)

type LoanHandler interface {
	GetByID(c echo.Context) error
	Apply(c echo.Context) error
	GetAll(c echo.Context) error
}

type loanHandler struct {
	loanSrv services.LoanService
}

func NewLoanHandler(loanSrv services.LoanService) LoanHandler {
	return &loanHandler{loanSrv}
}

func (h *loanHandler) GetByID(c echo.Context) error {
	applicationId := c.Param("applicationId")
	loan, err := h.loanSrv.GetByID(applicationId)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"message": "Loan application not found",
			"reason": "applicationId not found: " + applicationId,
		})
	}
	return c.JSON(http.StatusOK, loan)
}

func (h *loanHandler) Apply(c echo.Context) error {
	var req models.ApplyLoanRequest
	if err := c.Bind(&req); err != nil {
		fmt.Println(err)
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request body",
			"reason": err.Error(),
		})
	}
	
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request body",
			"reason": err.Error(),
		})
	}

	loanRes, err := h.loanSrv.Apply(req)
	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"message": "Loan apply fail!",
			"reason": err.Error(),
		})
	}
	return c.JSON(http.StatusOK, loanRes)
}

func (h *loanHandler) GetAll(c echo.Context) (err error) {
	query := models.ListLoansQuery{Page: 1, Limit: 10}
	if err = c.Bind(&query); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid query",
			"reason": err.Error(),
		})
	}

	if err = c.Validate(&query); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "invalid query",
			"reason": err.Error(),
		})
	}
	
	loanRes, err := h.loanSrv.GetAll(query)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, loanRes)
}


// {
//   "message": "Invalid request body",
//   "reason": "missing required fields: fullName, monthlyIncome, loanAmount, loanPurpose, age, phoneNumber, email"
// }

// TODO: implement. Bind models.ApplyLoanRequest, validate, call h.svc.Apply.
// Success: 200 + ApplyLoanResponse. Bad request: 400 + {message:"Invalid request body", reason:...}.

// TODO: implement. Read :applicationId, call h.svc.GetByID.
// Success: 200 + LoanApplication. Not found: 404 + {message:"Loan application not found", reason:...}.

// TODO: implement. Bind query (page, limit, eligible, purpose), call h.svc.List.
// Success: 200 + ListLoansResponse.
