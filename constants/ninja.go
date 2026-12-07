package constants

import "go.stellar.af/stellar-ip-ranges/types"

// NINJA_IP4 contains the NinjaOne Remote addresses for NC-1 through NC-8 in us-west-2.
var NINJA_IP4 = types.List{
	// NC-1
	"52.34.129.87",
	"52.13.36.180",
	"44.245.136.163",
	// NC-2
	"35.164.53.200",
	"52.27.27.201",
	"44.232.239.255",
	// NC-3
	"52.35.89.62",
	"52.37.179.97",
	"44.238.0.90",
	// NC-4
	"52.33.24.0",
	"44.226.168.60",
	"44.244.183.35",
	// NC-5
	"35.155.38.70",
	"35.80.122.79",
	"34.214.137.89",
	// NC-6
	"44.246.7.150",
	"52.13.226.123",
	"54.186.60.125",
	// NC-7
	"52.34.162.185",
	"44.245.76.34",
	"35.165.85.4",
	// NC-8
	"44.225.175.196",
	"52.43.69.90",
	"34.213.193.8",
}

var NINJA_DOMAINS = types.List{
	"nc-1-us-west-2.ninjarmm.net",
	"nc-2-us-west-2.ninjarmm.net",
	"nc-3-us-west-2.ninjarmm.net",
	"nc-4-us-west-2.ninjarmm.net",
	"nc-5-us-west-2.ninjarmm.net",
	"nc-6-us-west-2.ninjarmm.net",
	"nc-7-us-west-2.ninjarmm.net",
	"nc-8-us-west-2.ninjarmm.net",
	"*.rmmservice.com",
	"*.ninjarmm.com",
	"*.ninjarmm.net",
}
