package deal

type Deal struct {
	obrok     float64
	years     int
	startYear int
	sum       float64
	loan      float64
	own       float64
	payment   float64
	total     float64
	ratio     float64
}

func NewDeal(obrok float64, full bool, years int) *Deal {
	d := &Deal{obrok: obrok, years: years}
	d.sum = 0
	share := 0.0
	d.loan = d.sum * share
	d.own = 0.0
	d.payment = 0
	d.total = 0.0
	d.ratio = 0.0
	return d
}
func (d *Deal) GetSum() float64     { return d.sum }
func (d *Deal) GetLoan() float64    { return d.loan }
func (d *Deal) GetOwn() float64     { return d.own }
func (d *Deal) GetPayment() float64 { return d.payment }
func (d *Deal) GetTotal() float64   { return d.total }
func (d *Deal) GetRatio() float64   { return d.ratio }

func main() {}
