// Package deleg3 is the wire schema of the deleg3 protocol: every message,
// signed object, log entry and stored credential, as greenpack structs.
//
// Read it together with crusty/docs/DELEGATE3.md, which says what each field
// means and how each object is checked. This file says how the bytes look.
//
// Rules (DELEGATE3.md §1.1):
//
//   - The encoding is greenpack: msgpack2 maps whose keys are the field
//     name, the zid and a type clue ("BankID_zid02_ary"). Fields are written
//     in zid order; empty fields are omitted, except fixed-size arrays,
//     which are always written.
//   - Every struct has Critical at zid 0: the zids, of that same struct, that
//     a reader must understand. A reader that does not know one of them
//     rejects the object. Top-level structs also have Kind at zid 1, which
//     must equal the expected type code.
//   - Signatures and MACs cover the exact bytes of a TBS (to-be-signed)
//     struct, carried as an opaque []byte next to the signatures. Nothing is
//     ever re-encoded to be verified. A reader verifies first, then decodes.
//   - Decoding uses the strict profile of DELEGATE3.md §1.1. Duplicate zids,
//     nil, binary keys, a known zid with a different name or clue, a
//     fixed-size field of the wrong length, invalid UTF-8 and trailing
//     bytes are all rejected.
//   - zids are dense and never reused. A field is retired by changing its
//     type to struct{} and tagging it msg:",deprecated".
//
// Sizes of fixed arrays come from the single suite (DELEGATE3.md §1.4).
package deleg3

//go:generate greenpack -strict

// Type codes for the Kind field of top-level structs (DELEGATE3.md §17.3).
// Kind fields are declared as plain uint8, so their keys carry the clue
// "u08" and state the value's type. A field of a named type would get the
// clue "rct" (greenpack's convention, which keeps the key stable if the
// named type's underlying type changes).
const (
	KindServiceCertTBS         uint8 = 0x20
	KindTrustBundleTBS         uint8 = 0x21
	KindRootRotationTBS        uint8 = 0x22
	KindWitnessSetTBS          uint8 = 0x23
	KindTrustState             uint8 = 0x24
	KindTreeHeadTBS            uint8 = 0x30
	KindLogEntry               uint8 = 0x31
	KindClientHello            uint8 = 0x38
	KindServerHelloBody        uint8 = 0x39
	KindClientFinishBody       uint8 = 0x3A
	KindEnrollFinishBody       uint8 = 0x3B
	KindServerFinishBody       uint8 = 0x3C
	KindControlMsg             uint8 = 0x3D
	KindCallAttestationTBS     uint8 = 0x40
	KindCallEndTBS             uint8 = 0x41
	KindTxnRequestTBS          uint8 = 0x50
	KindTxnApprovalTBS         uint8 = 0x51
	KindTxnCommit              uint8 = 0x52
	KindDeviceCredential       uint8 = 0x60
	KindDeviceEnrollment       uint8 = 0x61
	KindEnrollApprovalTBS      uint8 = 0x62
	KindBranchEnrollAuthTBS    uint8 = 0x63
	KindBranchEnrollConfirmTBS uint8 = 0x64
	KindDeviceRevokeTBS        uint8 = 0x65
	KindSasMismatchTBS         uint8 = 0x66
	KindPseudonymCommit        uint8 = 0x67
	KindEnrollQR               uint8 = 0x68
	KindIdpEvidenceTBS         uint8 = 0x70
	KindTelEvidenceTBS         uint8 = 0x71
	KindDaEvidenceTBS          uint8 = 0x72
	KindTxnEvidenceTBS         uint8 = 0x73
	KindReleaseManifestTBS     uint8 = 0x80
)

// ---------------------------------------------------------------------------
// Signed envelopes. Each carries the TBS bytes and the signatures over them.

// RootSigned is a root-signed object: a ServiceCert, a TrustBundle, or the
// root half of a WitnessSet. Both signatures are over TBS with the context
// for that object (DELEGATE3.md §17.2).
type RootSigned struct {
	Critical   []uint16    `zid:"0"`
	TBS        []byte      `zid:"1"`
	SigMLDSA87 [4627]byte  `zid:"2"`
	SigSLH192s [16224]byte `zid:"3"`
}

// NodeSig is one AZ node's ML-DSA-65 signature.
type NodeSig struct {
	Critical     []uint16   `zid:"0"`
	AZCertSerial [16]byte   `zid:"1"`
	Sig          [3309]byte `zid:"2"`
}

// QuorumSigned is signed by two distinct AZ nodes: SignedAttestation,
// SignedCallEnd, SignedTxnRequest. SigA's serial is bytewise less than SigB's.
type QuorumSigned struct {
	Critical []uint16 `zid:"0"`
	TBS      []byte   `zid:"1"`
	SigA     NodeSig  `zid:"2"`
	SigB     NodeSig  `zid:"3"`
}

// DeviceSigned is dual-signed by a device: ML-DSA-65 sign key and
// SLH-DSA-SHA2-128s approve key. TxnApproval, EnrollApproval.
type DeviceSigned struct {
	Critical []uint16   `zid:"0"`
	TBS      []byte     `zid:"1"`
	SigDSA   [3309]byte `zid:"2"`
	SigSLH   [7856]byte `zid:"3"`
}

// SLHSigned is signed by one SLH-DSA-SHA2-128s key (BES).
// BranchEnrollAuth, BranchEnrollConfirm.
type SLHSigned struct {
	Critical []uint16   `zid:"0"`
	TBS      []byte     `zid:"1"`
	Sig      [7856]byte `zid:"2"`
}

// ---------------------------------------------------------------------------
// §3 Service certificates

type ServiceCertTBS struct {
	Critical     []uint16 `zid:"0"`
	Kind         uint8    `zid:"1"`
	Role         uint8    `zid:"2"` // 1 fe, 2 az, 3 log, 4 bes, 5 release
	NodeIndex    uint8    `zid:"3"` // 1..3 for az; 0 otherwise
	Serial       [16]byte `zid:"4"`
	BankID       [32]byte `zid:"5"`
	IssuerRootID [32]byte `zid:"6"`
	NotBefore    uint64   `zid:"7"`
	NotAfter     uint64   `zid:"8"`
	KeyAlg       uint8    `zid:"9"`  // 1 ML-DSA-65, 2 SLH-DSA-SHA2-128s, 3 SLH-DSA-SHAKE-192s
	PublicKey    []byte   `zid:"10"` // exact size for KeyAlg
}

// ---------------------------------------------------------------------------
// §4 Trust state, bundle, witnesses, root rotation

type CapabilityEntry struct {
	Critical    []uint16 `zid:"0"`
	ID          uint32   `zid:"1"`
	Sensitive   bool     `zid:"2"`
	Name        string   `zid:"3"` // ASCII, e.g. "payment.initiate"
	DisplayText string   `zid:"4"`
}

type TrustBundleTBS struct {
	Critical       []uint16          `zid:"0"`
	Kind           uint8             `zid:"1"`
	BankID         [32]byte          `zid:"2"`
	RootID         [32]byte          `zid:"3"`
	RootEpoch      uint32            `zid:"4"`
	BundleSeq      uint64            `zid:"5"`
	IssuedAt       uint64            `zid:"6"`
	BankName       string            `zid:"7"`  // 1..64 bytes
	Certs          []RootSigned      `zid:"8"`  // service certificates
	RevokedSerials [][]byte          `zid:"9"`  // each exactly 16 bytes
	Capabilities   []CapabilityEntry `zid:"10"` // IDs strictly increasing
	WordlistHash   [32]byte          `zid:"11"`
}

type WitnessEntry struct {
	Critical  []uint16 `zid:"0"`
	WitnessID [16]byte `zid:"1"`
	Operator  string   `zid:"2"` // 1..64 bytes
	PublicKey [32]byte `zid:"3"` // SLH-DSA-SHA2-128s
}

type WitnessSetTBS struct {
	Critical  []uint16       `zid:"0"`
	Kind      uint8          `zid:"1"`
	BankID    [32]byte       `zid:"2"`
	SetSeq    uint32         `zid:"3"`
	K         uint8          `zid:"4"` // n + 1 < 2k and k ≤ n
	Witnesses []WitnessEntry `zid:"5"` // 4..16, IDs strictly increasing
}

// WitnessSig is a witness's SLH-DSA-SHA2-128s signature: over a
// TreeHeadTBS (ctx witness-cosign) or a WitnessSetTBS (ctx witness-set).
type WitnessSig struct {
	Critical  []uint16   `zid:"0"`
	WitnessID [16]byte   `zid:"1"`
	Sig       [7856]byte `zid:"2"`
}

type WitnessSet struct {
	Critical []uint16     `zid:"0"`
	Root     RootSigned   `zid:"1"` // TBS is a WitnessSetTBS
	Cosigs   []WitnessSig `zid:"2"` // ≥ k of the previous set; empty only when shipped
}

type RootRotationTBS struct {
	Critical        []uint16   `zid:"0"`
	Kind            uint8      `zid:"1"`
	BankID          [32]byte   `zid:"2"`
	NewRootEpoch    uint32     `zid:"3"`
	NewMLDSA87PK    [2592]byte `zid:"4"`
	NewSLH192sPK    [48]byte   `zid:"5"`
	NewNextRootHash [32]byte   `zid:"6"`
	IssuedAt        uint64     `zid:"7"`
}

type RootRotation struct {
	Critical      []uint16    `zid:"0"`
	TBS           []byte      `zid:"1"`
	NewSigMLDSA87 [4627]byte  `zid:"2"`
	NewSigSLH192s [16224]byte `zid:"3"`
	OldSigMLDSA87 []byte      `zid:"4"` // empty, or 4627 bytes
	OldSigSLH192s []byte      `zid:"5"` // empty iff OldSigMLDSA87 is
}

// TrustState is the app's persisted view of the bank (sealed, §13.3).
type TrustState struct {
	Critical        []uint16       `zid:"0"`
	Kind            uint8          `zid:"1"`
	BankID          [32]byte       `zid:"2"`
	RootEpoch       uint32         `zid:"3"`
	RootMLDSA87PK   [2592]byte     `zid:"4"`
	RootSLH192sPK   [48]byte       `zid:"5"`
	NextRootHash    [32]byte       `zid:"6"`
	WitnessSet      WitnessSet     `zid:"7"`
	Bundle          RootSigned     `zid:"8"` // TBS is a TrustBundleTBS
	LastTreeHead    SignedTreeHead `zid:"9"`
	PendingRotation []byte         `zid:"10"` // empty, or an encoded Logged of a RootRotation
}

// ---------------------------------------------------------------------------
// §5 Transparency log

// LogEntry is a leaf of the log. leaf_hash = SHA256(0x00 ‖ encoded LogEntry).
type LogEntry struct {
	Critical  []uint16 `zid:"0"`
	Kind      uint8    `zid:"1"`
	EntryType uint8    `zid:"2"` // §17.3
	LoggedAt  uint64   `zid:"3"`
	Body      []byte   `zid:"4"` // the encoded object
}

type InclusionProof struct {
	Critical  []uint16 `zid:"0"`
	LeafIndex uint64   `zid:"1"`
	TreeSize  uint64   `zid:"2"`
	Path      [][]byte `zid:"3"` // each exactly 32 bytes, in RFC 9162 order
}

type ConsistencyProof struct {
	Critical   []uint16 `zid:"0"`
	FirstSize  uint64   `zid:"1"`
	SecondSize uint64   `zid:"2"`
	Path       [][]byte `zid:"3"` // each exactly 32 bytes
}

type TreeHeadTBS struct {
	Critical      []uint16 `zid:"0"`
	Kind          uint8    `zid:"1"`
	BankID        [32]byte `zid:"2"`
	LogCertSerial [16]byte `zid:"3"`
	TreeSize      uint64   `zid:"4"`
	RootHash      [32]byte `zid:"5"`
	BankTime      uint64   `zid:"6"`
}

type SignedTreeHead struct {
	Critical []uint16     `zid:"0"`
	TBS      []byte       `zid:"1"`
	LogSig   [7856]byte   `zid:"2"`
	Cosigs   []WitnessSig `zid:"3"`
}

// Logged delivers a logged object to the app with its proofs.
type Logged struct {
	Critical []uint16         `zid:"0"`
	Entry    []byte           `zid:"1"` // the encoded LogEntry, exactly as hashed
	Proof    InclusionProof   `zid:"2"`
	STH      SignedTreeHead   `zid:"3"`
	Cons     ConsistencyProof `zid:"4"` // from the app's last accepted head to STH
}

// ---------------------------------------------------------------------------
// §6 Handshake

type ClientHello struct {
	Critical     []uint16   `zid:"0"`
	Kind         uint8      `zid:"1"`
	Protocol     uint16     `zid:"2"` // 0x0D03
	Suite        uint16     `zid:"3"` // 0x0001
	Purpose      uint8      `zid:"4"` // 1 customer, 2 enrollment, 3 employee
	NonceC       [32]byte   `zid:"5"`
	BankID       [32]byte   `zid:"6"`
	RootEpoch    uint32     `zid:"7"`
	BundleSeq    uint64     `zid:"8"`
	LastTreeSize uint64     `zid:"9"`
	EkMLKEM      [1568]byte `zid:"10"`
	PkFrodo      [9616]byte `zid:"11"`
}

type ServerHelloBody struct {
	Critical  []uint16         `zid:"0"`
	Kind      uint8            `zid:"1"`
	NonceB    [32]byte         `zid:"2"`
	CtMLKEM   [1568]byte       `zid:"3"`
	CtFrodo   [9720]byte       `zid:"4"`
	FECert    RootSigned       `zid:"5"`
	RootEpoch uint32           `zid:"6"`
	BundleSeq uint64           `zid:"7"`
	STH       SignedTreeHead   `zid:"8"`
	Cons      ConsistencyProof `zid:"9"`
}

type ServerHello struct {
	Critical []uint16   `zid:"0"`
	Body     []byte     `zid:"1"` // encoded ServerHelloBody
	SigFE    [3309]byte `zid:"2"` // over th1
	MacFE    [32]byte   `zid:"3"` // over th1p
}

// ClientFinishBody is CF's body for purposes 1 and 3.
type ClientFinishBody struct {
	Critical []uint16 `zid:"0"`
	Kind     uint8    `zid:"1"`
	DeviceID [16]byte `zid:"2"`
	Epoch    uint32   `zid:"3"`
}

// EnrollFinishBody is CF's body for purpose 2.
type EnrollFinishBody struct {
	Critical  []uint16   `zid:"0"`
	Kind      uint8      `zid:"1"`
	EnrollRef [16]byte   `zid:"2"`
	SignPK    [1952]byte `zid:"3"`
	ApprovePK [32]byte   `zid:"4"`
}

type ClientFinish struct {
	Critical []uint16   `zid:"0"`
	Body     []byte     `zid:"1"` // encoded ClientFinishBody or EnrollFinishBody
	SigDSA   [3309]byte `zid:"2"` // device sign key over th2 (or the new key: pop)
	SigSLH   []byte     `zid:"3"` // purpose 2 only: 7856 bytes, the new approve key over th2
	Mac      [32]byte   `zid:"4"` // over th2p
}

type ServerFinishBody struct {
	Critical []uint16 `zid:"0"`
	Kind     uint8    `zid:"1"`
	DeviceID [16]byte `zid:"2"` // purpose 2: assigned by DA; otherwise zero
	Epoch    uint32   `zid:"3"` // purpose 2: 1; otherwise 0
}

type ServerFinish struct {
	Critical []uint16 `zid:"0"`
	Body     []byte   `zid:"1"` // encoded ServerFinishBody
	Mac      [32]byte `zid:"2"` // over th3
}

// ControlMsg travels on record stream 0. Payload's type depends on Op.
type ControlMsg struct {
	Critical []uint16 `zid:"0"`
	Kind     uint8    `zid:"1"`
	Op       uint8    `zid:"2"` // DELEGATE3.md §6.7
	Payload  []byte   `zid:"3"`
}

type FetchRequest struct {
	Critical []uint16 `zid:"0"`
	What     uint8    `zid:"1"` // 1 bundle, 2 witness-set, 3 rotation, 4 tree-head, 5 device list
}

type HeartbeatRequest struct {
	Critical []uint16 `zid:"0"`
	CallID   [16]byte `zid:"1"`
	AppNonce [16]byte `zid:"2"`
}

type CallRef struct {
	Critical []uint16 `zid:"0"`
	CallID   [16]byte `zid:"1"`
}

type StartCall struct {
	Critical []uint16 `zid:"0"`
	Medium   uint8    `zid:"1"` // 1 voice, 2 video, 3 chat
}

// EnrollPrompt asks the approving device to pick the new device's words.
type EnrollPrompt struct {
	Critical       []uint16         `zid:"0"`
	EnrollBinding  [32]byte         `zid:"1"`
	KeysHash       [32]byte         `zid:"2"`
	DeviceLabel    string           `zid:"3"`
	ApproxLocation string           `zid:"4"`
	Candidates     []FingerprintSet `zid:"5"` // exactly 4, in random order
}

type FingerprintSet struct {
	Critical []uint16 `zid:"0"`
	Words    []uint16 `zid:"1"` // exactly 4 word indexes, each < 2048
}

// ---------------------------------------------------------------------------
// §8 Call attestations and CallEnd (both QuorumSigned)

type CallAttestationTBS struct {
	Critical       []uint16 `zid:"0"`
	Kind           uint8    `zid:"1"`
	Serial         [16]byte `zid:"2"`
	InitialSerial  [16]byte `zid:"3"`
	HeartbeatSeq   uint32   `zid:"4"`
	BankID         [32]byte `zid:"5"`
	CallID         [16]byte `zid:"6"`
	CallOrigin     uint8    `zid:"7"` // 1 customer, 2 bank
	Medium         uint8    `zid:"8"` // 1 voice, 2 video, 3 chat
	SessionBinding [32]byte `zid:"9"`
	Pseudonym      [16]byte `zid:"10"`
	AppNonce       [16]byte `zid:"11"` // zero in an Offer
	Capabilities   []uint32 `zid:"12"` // strictly increasing
	IssuedAt       uint64   `zid:"13"`
	NotAfter       uint64   `zid:"14"`
}

type CallEndTBS struct {
	Critical       []uint16 `zid:"0"`
	Kind           uint8    `zid:"1"`
	Serial         [16]byte `zid:"2"`
	BankID         [32]byte `zid:"3"`
	CallID         [16]byte `zid:"4"`
	SessionBinding [32]byte `zid:"5"`
	Reason         uint8    `zid:"6"` // 1 ended, 2 transferred, 3 agent revoked, 4 expired
	IssuedAt       uint64   `zid:"7"`
}

// ---------------------------------------------------------------------------
// §9 Transactions

type TxnRequestTBS struct {
	Critical                 []uint16 `zid:"0"`
	Kind                     uint8    `zid:"1"`
	TxnID                    [16]byte `zid:"2"`
	BankID                   [32]byte `zid:"3"`
	CallID                   [16]byte `zid:"4"`
	AttestationInitialSerial [16]byte `zid:"5"`
	SessionBinding           [32]byte `zid:"6"`
	TxnKind                  uint8    `zid:"7"` // 1 payment, 2 add payee, 3 contact details, 4 limits
	AccountMasked            string   `zid:"8"`
	AmountMinor              uint64   `zid:"9"`
	Currency                 string   `zid:"10"` // ISO 4217, 3 uppercase letters, or empty
	PayeeName                string   `zid:"11"`
	PayeeAccount             string   `zid:"12"`
	Purpose                  string   `zid:"13"` // the bank's description
	CreatedAt                uint64   `zid:"14"`
	ExpiresAt                uint64   `zid:"15"`
	Nonce                    [32]byte `zid:"16"`
}

// TxnCommit is the log body for a txn-request: a hiding commitment.
type TxnCommit struct {
	Critical    []uint16 `zid:"0"`
	Kind        uint8    `zid:"1"`
	TxnID       [16]byte `zid:"2"`
	RequestHash [32]byte `zid:"3"` // SHA3(L("txn-commit") ‖ TBS bytes)
	SigA        NodeSig  `zid:"4"`
	SigB        NodeSig  `zid:"5"`
}

type TxnApprovalTBS struct {
	Critical       []uint16 `zid:"0"`
	Kind           uint8    `zid:"1"`
	RequestHash    [32]byte `zid:"2"`
	Decision       uint8    `zid:"3"` // 1 approve, 2 decline
	DeviceID       [16]byte `zid:"4"`
	Epoch          uint32   `zid:"5"`
	SessionBinding [32]byte `zid:"6"`
}

// TxnOffer delivers a transaction request to the app (control op 6): the
// logged commitment and the full quorum-signed request it commits to.
type TxnOffer struct {
	Critical []uint16     `zid:"0"`
	Logged   Logged       `zid:"1"` // Entry.Body is a TxnCommit
	Request  QuorumSigned `zid:"2"` // TBS is a TxnRequestTBS
}

// ---------------------------------------------------------------------------
// §11–12 Devices, enrollment, revocation

// DeviceCredential is the device's secret credential (sealed, never sent).
type DeviceCredential struct {
	Critical     []uint16 `zid:"0"`
	Kind         uint8    `zid:"1"`
	DeviceKind   uint8    `zid:"2"` // 1 customer, 2 employee
	BankID       [32]byte `zid:"3"`
	DeviceID     [16]byte `zid:"4"`
	Epoch        uint32   `zid:"5"`
	SignSeed     [32]byte `zid:"6"`
	ApproveSeeds [48]byte `zid:"7"`
	PSK          [32]byte `zid:"8"`
}

type EnrollQR struct {
	Critical  []uint16 `zid:"0"`
	Kind      uint8    `zid:"1"`
	Path      uint8    `zid:"2"` // 1 existing device, 2 branch
	BankID    [32]byte `zid:"3"`
	EnrollRef [16]byte `zid:"4"`
	ES        [32]byte `zid:"5"`
}

type EnrollApprovalTBS struct {
	Critical         []uint16 `zid:"0"`
	Kind             uint8    `zid:"1"`
	BankID           [32]byte `zid:"2"`
	EnrollBinding    [32]byte `zid:"3"`
	KeysHash         [32]byte `zid:"4"`
	DeviceLabel      string   `zid:"5"`
	ApproverDeviceID [16]byte `zid:"6"`
	ApproverEpoch    uint32   `zid:"7"`
}

type BranchEnrollAuthTBS struct {
	Critical         []uint16 `zid:"0"`
	Kind             uint8    `zid:"1"`
	BankID           [32]byte `zid:"2"`
	EnrollRef        [16]byte `zid:"3"`
	CustomerRef      [32]byte `zid:"4"`
	DeviceKind       uint8    `zid:"5"`
	OfficerPseudonym [16]byte `zid:"6"`
	IssuedAt         uint64   `zid:"7"`
	ExpiresAt        uint64   `zid:"8"`
}

type BranchEnrollConfirmTBS struct {
	Critical  []uint16 `zid:"0"`
	Kind      uint8    `zid:"1"`
	BankID    [32]byte `zid:"2"`
	EnrollRef [16]byte `zid:"3"`
	KeysHash  [32]byte `zid:"4"`
	IssuedAt  uint64   `zid:"5"`
}

type DeviceEnrollment struct {
	Critical          []uint16   `zid:"0"`
	Kind              uint8      `zid:"1"`
	BankID            [32]byte   `zid:"2"`
	CustomerRef       [32]byte   `zid:"3"`
	DeviceKind        uint8      `zid:"4"`
	DeviceID          [16]byte   `zid:"5"`
	Epoch             uint32     `zid:"6"`
	SignPK            [1952]byte `zid:"7"`
	ApprovePK         [32]byte   `zid:"8"`
	Path              uint8      `zid:"9"`
	AuthorizationHash [32]byte   `zid:"10"`
	ActiveFrom        uint64     `zid:"11"`
}

type DeviceRevokeTBS struct {
	Critical       []uint16 `zid:"0"`
	Kind           uint8    `zid:"1"`
	BankID         [32]byte `zid:"2"`
	CustomerRef    [32]byte `zid:"3"`
	TargetDeviceID [16]byte `zid:"4"`
	TargetEpoch    uint32   `zid:"5"`
	Reason         uint8    `zid:"6"`
	ByDeviceID     [16]byte `zid:"7"` // zero when BES revokes
	ByEpoch        uint32   `zid:"8"`
}

// DeviceRevoke is signed by the revoking device (both keys), or by BES
// (SigDSA empty, SigSLH by BES).
type DeviceRevoke struct {
	Critical []uint16   `zid:"0"`
	TBS      []byte     `zid:"1"`
	SigDSA   []byte     `zid:"2"` // empty, or 3309 bytes
	SigSLH   [7856]byte `zid:"3"`
}

// DeviceList answers FetchRequest.What = 5: every device-enrollment and
// device-revoke entry for the customer.
type DeviceList struct {
	Critical []uint16 `zid:"0"`
	Entries  []Logged `zid:"1"`
}

// ---------------------------------------------------------------------------
// §13 SAS mismatch, pseudonym commitments

type SasMismatchTBS struct {
	Critical       []uint16 `zid:"0"`
	Kind           uint8    `zid:"1"`
	CallID         [16]byte `zid:"2"`
	InitialSerial  [16]byte `zid:"3"`
	SessionBinding [32]byte `zid:"4"`
}

type SasMismatch struct {
	Critical []uint16   `zid:"0"`
	TBS      []byte     `zid:"1"`
	SigDSA   [3309]byte `zid:"2"`
}

type PseudonymCommit struct {
	Critical   []uint16 `zid:"0"`
	Kind       uint8    `zid:"1"`
	Pseudonym  [16]byte `zid:"2"`
	Commitment [32]byte `zid:"3"` // SHA3(L("pseudonym-commit") ‖ salt ‖ pseudonym ‖ employee_id)
}

// ---------------------------------------------------------------------------
// §14 Releases

type ReleaseManifestTBS struct {
	Critical   []uint16 `zid:"0"`
	Kind       uint8    `zid:"1"`
	BankID     [32]byte `zid:"2"`
	Component  string   `zid:"3"`
	Version    string   `zid:"4"`
	ModuleSHA3 [32]byte `zid:"5"`
	SBOMSHA3   [32]byte `zid:"6"`
	IssuedAt   uint64   `zid:"7"`
}

type ReleaseManifest struct {
	Critical []uint16    `zid:"0"`
	TBS      []byte      `zid:"1"`
	Sig      [16224]byte `zid:"2"`
}

// ---------------------------------------------------------------------------
// §16 Evidence (bank-internal)

type EvidenceMac struct {
	Critical  []uint16 `zid:"0"`
	Recipient uint8    `zid:"1"` // 1..3 AZ node, 4 LOG
	Mac       [32]byte `zid:"2"`
}

type Evidence struct {
	Critical []uint16      `zid:"0"`
	TBS      []byte        `zid:"1"` // one of the *EvidenceTBS
	Macs     []EvidenceMac `zid:"2"`
}

type IdpEvidenceTBS struct {
	Critical            []uint16 `zid:"0"`
	Kind                uint8    `zid:"1"`
	RequestID           [16]byte `zid:"2"`
	IssuedAt            uint64   `zid:"3"`
	ExpiresAt           uint64   `zid:"4"`
	EmpTag              [32]byte `zid:"5"`
	Pseudonym           [16]byte `zid:"6"`
	DeviceClass         uint8    `zid:"7"` // 1 phone, 2 browser, 3 managed
	EmployeeDeviceID    [16]byte `zid:"8"`
	LastStrongAuth      uint64   `zid:"9"`
	Status              uint8    `zid:"10"` // 1 active, 2 suspended
	OnShift             bool     `zid:"11"`
	RoleMaxCapabilities []uint32 `zid:"12"`
}

type TelEvidenceTBS struct {
	Critical      []uint16 `zid:"0"`
	Kind          uint8    `zid:"1"`
	RequestID     [16]byte `zid:"2"`
	IssuedAt      uint64   `zid:"3"`
	ExpiresAt     uint64   `zid:"4"`
	CallID        [16]byte `zid:"5"`
	EmpTag        [32]byte `zid:"6"`
	CallOrigin    uint8    `zid:"7"`
	Medium        uint8    `zid:"8"`
	CustomerRef   [32]byte `zid:"9"`
	State         uint8    `zid:"10"` // 1 assigned, 2 ended, 3 transferred
	CallAllowance []uint32 `zid:"11"`
}

type DaEvidenceTBS struct {
	Critical       []uint16 `zid:"0"`
	Kind           uint8    `zid:"1"`
	RequestID      [16]byte `zid:"2"`
	IssuedAt       uint64   `zid:"3"`
	ExpiresAt      uint64   `zid:"4"`
	SessionBinding [32]byte `zid:"5"`
	CustomerRef    [32]byte `zid:"6"`
	DeviceID       [16]byte `zid:"7"`
	Epoch          uint32   `zid:"8"`
	Live           bool     `zid:"9"`
}

type TxnEvidenceTBS struct {
	Critical    []uint16 `zid:"0"`
	Kind        uint8    `zid:"1"`
	RequestID   [16]byte `zid:"2"`
	IssuedAt    uint64   `zid:"3"`
	ExpiresAt   uint64   `zid:"4"`
	RequestHash [32]byte `zid:"5"`
	CallID      [16]byte `zid:"6"`
	TxnID       [16]byte `zid:"7"`
}
