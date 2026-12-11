// Package station is an OCPP-J Charging Station client: it connects to a
// CSMS, reconnects with backoff, and provides typed Call and Handle.
//
// It does not queue messages while disconnected, follow the BootNotification
// retry interval, or manage several stations; a caller running many keeps its
// own map of *Station.
package station
