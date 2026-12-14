package models

type Expense struct {
	ID            int
	Description   string
	Amount        int
	Date          string
	CategoryID    int
	CategoryName  string
}

type EditExpenseData struct{
	Expense     Expense
	Categories  []Category
	Error       string
	AmountValue string
}

type HomeData struct {
    Expenses   []Expense
    Categories []Category

    SelectedCategory string
    DateFrom         string
    DateTo           string
}