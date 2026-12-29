package geo

import "math"

// UTM projects between longitude/latitude degrees and a transverse Mercator grid
// using the sixth-order Krüger series, as PROJ does.
type UTM struct {
	lon0, falseNorthing, radius, e float64
	forward, inverse               [6]float64
}

func newUTM(flattening float64, zone int, south bool) *UTM {
	const a, k0 = 6378137.0, 0.9996
	n := flattening / (2 - flattening)
	n2, n3, n4, n5, n6 := n*n, n*n*n, n*n*n*n, n*n*n*n*n, n*n*n*n*n*n
	u := &UTM{
		lon0:   float64(zone*6-183) * math.Pi / 180,
		radius: k0 * a / (1 + n) * (1 + n2/4 + n4/64 + n6/256),
		e:      math.Sqrt(flattening * (2 - flattening)),
		forward: [6]float64{
			n/2 - 2*n2/3 + 5*n3/16 + 41*n4/180 - 127*n5/288 + 7891*n6/37800,
			13*n2/48 - 3*n3/5 + 557*n4/1440 + 281*n5/630 - 1983433*n6/1935360,
			61*n3/240 - 103*n4/140 + 15061*n5/26880 + 167603*n6/181440,
			49561*n4/161280 - 179*n5/168 + 6601661*n6/7257600,
			34729*n5/80640 - 3418889*n6/1995840,
			212378941 * n6 / 319334400,
		},
		inverse: [6]float64{
			n/2 - 2*n2/3 + 37*n3/96 - n4/360 - 81*n5/512 + 96199*n6/604800,
			n2/48 + n3/15 - 437*n4/1440 + 46*n5/105 - 1118711*n6/3870720,
			17*n3/480 - 37*n4/840 - 209*n5/4480 + 5569*n6/90720,
			4397*n4/161280 - 11*n5/504 - 830251*n6/7257600,
			4583*n5/161280 - 108847*n6/3991680,
			20648693 * n6 / 638668800,
		},
	}
	if south {
		u.falseNorthing = 10000000
	}
	return u
}

// SaoPaulo is EPSG:31983, SIRGAS 2000 / UTM 23S.
func SaoPaulo() *UTM { return newUTM(1/298.257222101, 23, true) }

// NewYork is EPSG:32618, WGS 84 / UTM 18N.
func NewYork() *UTM { return newUTM(1/298.257223563, 18, false) }

func (u *UTM) Forward(lon, lat float64) (float64, float64) {
	phi, lambda := lat*math.Pi/180, lon*math.Pi/180-u.lon0
	t := math.Sinh(math.Atanh(math.Sin(phi)) - u.e*math.Atanh(u.e*math.Sin(phi)))
	xi := math.Atan2(t, math.Cos(lambda))
	eta := math.Atanh(math.Sin(lambda) / math.Sqrt(1+t*t))
	x, y := eta, xi
	for i, c := range u.forward {
		k := 2 * float64(i+1)
		y += c * math.Sin(k*xi) * math.Cosh(k*eta)
		x += c * math.Cos(k*xi) * math.Sinh(k*eta)
	}
	return 500000 + u.radius*x, u.falseNorthing + u.radius*y
}

func (u *UTM) Inverse(x, y float64) (float64, float64) {
	xi := (y - u.falseNorthing) / u.radius
	eta := (x - 500000) / u.radius
	xp, yp := xi, eta
	for i, c := range u.inverse {
		k := 2 * float64(i+1)
		xp -= c * math.Sin(k*xi) * math.Cosh(k*eta)
		yp -= c * math.Cos(k*xi) * math.Sinh(k*eta)
	}
	chi := math.Asin(math.Sin(xp) / math.Cosh(yp))
	lambda := math.Atan2(math.Sinh(yp), math.Cos(xp))
	psi := math.Atanh(math.Sin(chi))
	phi := chi
	for range 12 {
		phi = math.Asin(math.Tanh(psi + u.e*math.Atanh(u.e*math.Sin(phi))))
	}
	return (lambda + u.lon0) * 180 / math.Pi, phi * 180 / math.Pi
}
