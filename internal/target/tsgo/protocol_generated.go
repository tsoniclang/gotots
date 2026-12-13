// Code generated from schema/tsgo by go generate. DO NOT EDIT.

package tsgo

const pinnedToolModule = "github.com/microsoft/TypeScript/tsc"
const pinnedToolPackage = "github.com/microsoft/TypeScript/tsc/cmd/tsc"
const pinnedToolVersion = "v0.0.0-20261211212002-9cb19ed126c7"
const pinnedToolSum = "h1:b/nd3GJRFBvavIWuzAW+ZP9HQdkENRNtl6lYvzlFxQM="
const pinnedSchemaRevision = "9cb19ed126c7a88004cb64ef52b2ecbf26f56b42"
const pinnedSchemaContractDigest = "c8852c094211d51110a29c2a640f2a91e2b747e3f4f54d03286f9ea0257d7fc4"

const (
	protocolVersion                = 10
	headerOffsetMetadata           = 0
	headerOffsetHashLo0            = 4
	headerOffsetHashLo1            = 8
	headerOffsetHashHi0            = 12
	headerOffsetHashHi1            = 16
	headerOffsetParseOptions       = 20
	headerOffsetStringTableOffsets = 24
	headerOffsetStringTable        = 28
	headerOffsetExtendedData       = 32
	headerOffsetStructuredData     = 36
	headerOffsetNodes              = 40
	headerOffsetSourceFileId       = 44
	headerOffsetSourceFileLease    = 52
	headerOffsetBinderData         = 60
	headerSize                     = 64
	nodeLen                        = 28
	nodeOffsetKind                 = 0
	nodeOffsetPos                  = 4
	nodeOffsetEnd                  = 8
	nodeOffsetNext                 = 12
	nodeOffsetParent               = 16
	nodeOffsetData                 = 20
	nodeOffsetFlags                = 24
	kindNodeList                   = 4294967295
	nodeDataTypeChildren           = 0
	nodeDataTypeString             = 1073741824
	nodeDataTypeExtended           = 2147483648
	nodeStringIndexMask            = 16777215
	nodeExtendedDataMask           = 16777215
)
