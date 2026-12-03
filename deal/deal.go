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
	var share float64
	d := &Deal{obrok: obrok, years: years}
	d.sum = d.obrok * 100 / 6.0
	if full {
		share = 0.8
	} else {
		share = 0.75
	}
	d.loan = d.sum * share
	d.own = d.sum - d.loan
	d.payment = d.loan * 0.06
	d.total = d.own + d.payment*float64(d.years)
	d.ratio = d.total / d.sum
	return d
}
func (d *Deal) GetSum() float64     { return d.sum }
func (d *Deal) GetLoan() float64    { return d.loan }
func (d *Deal) GetOwn() float64     { return d.own }
func (d *Deal) GetPayment() float64 { return d.payment }
func (d *Deal) GetTotal() float64   { return d.total }
func (d *Deal) GetRatio() float64   { return d.ratio }
