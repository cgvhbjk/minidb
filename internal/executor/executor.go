package executor

// Value is a single cell in a row.
type Value interface{}

// Row is a sequence of column values.
type Row []Value

// Schema describes the output columns of an operator.
type Schema struct {
	Columns []string
}

// Operator is the Volcano/iterator model interface.
// Next returns (nil, nil) when exhausted.
type Operator interface {
	Open() error
	Next() (Row, error)
	Close() error
}

// Result holds the rows returned by executing a query.
type Result struct {
	Schema Schema
	Rows   []Row
}

// Collect drains an operator into a Result.
func Collect(op Operator) (*Result, error) {
	if err := op.Open(); err != nil {
		return nil, err
	}
	defer op.Close()

	res := &Result{}
	for {
		row, err := op.Next()
		if err != nil {
			return nil, err
		}
		if row == nil {
			break
		}
		res.Rows = append(res.Rows, row)
	}
	return res, nil
}
