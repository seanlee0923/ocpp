# OCPP 1.6

[한국어](../ocpp16.md) | **English**

The WebSocket subprotocol is `ocpp1.6`. This project supports only OCPP-J
(JSON over WebSocket); SOAP binding is not supported.

`profiles/ocpp16` provides the BootNotification registration gate and
commonly used Core inbound handlers: Heartbeat, StatusNotification,
Authorize, StartTransaction, MeterValues, StopTransaction, and
DataTransfer. On a session whose BootNotification was answered with `Pending`
or `Rejected`, other registered Actions are rejected with `ProtocolError`. A
reconnected session that sends no BootNotification is let through;
`SetRegistrationRestorer` applies a stored state to it.

Multiple callbacks that run after the BootNotificationConfirmation write can
be registered with `HandleBootNotificationAfter`. They run in registration
order and isolate each error or panic, allowing accepted Boot to be followed
by HeartbeatInterval, WebSocket ping, or vendor-specific configuration calls.

CSMS-directed convenience calls include ChangeConfiguration,
GetConfiguration, Reset, RemoteStartTransaction, RemoteStopTransaction,
ChangeAvailability, UnlockConnector, TriggerMessage, and DataTransfer. Any other generated Action can also be
used through `csms.Handle` or `csms.Call`.

The messages of the OCPP 1.6-J Security Whitepaper (edition 4) are provided
too: SignCertificate, SecurityEventNotification, LogStatusNotification and
SignedFirmwareStatusNotification inbound, and ExtendedTriggerMessage,
CertificateSigned, InstallCertificate, GetInstalledCertificateIds,
DeleteCertificate, GetLog and SignedUpdateFirmware outbound. Signing CSRs and
managing certificates and firmware are up to the application.

The OCPP 1.6 transaction ID is an integer assigned by the CSMS application.
idTag authorization, connector and transaction storage, and reservation and
charging profile policy are implemented in handlers.
