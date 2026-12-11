// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

const (
	TagTrace        = "trace"
	TagMetrics      = "metrics"
	TagLogger       = "log"
	TagLogSkip      = "log-skip"
	TagHTTPResponse = "http-response"
	TagHandler      = "handler"
	TagPackageJSON  = "packageJSON"
	TagOmitemptyAll = "tagOmitemptyAll"
)

const (
	TypeIDIOReader     = "io:Reader"
	TypeIDIOReadCloser = "io:ReadCloser"
)

const (
	PackageFmt                  = "fmt"
	PackageTime                 = "time"
	PackageContext              = "context"
	PackageStrconv              = "strconv"
	PackageFiber                = "github.com/gofiber/fiber/v3"
	PackageFiberAdaptor         = "github.com/gofiber/fiber/v3/middleware/adaptor"
	PackageFiberWebsocket       = "github.com/gofiber/contrib/v3/websocket"
	PackageSlog                 = "log/slog"
	PackageTrace                = "go.opentelemetry.io/otel/trace"
	PackageOTEL                 = "go.opentelemetry.io/otel"
	PackagePrometheus           = "github.com/prometheus/client_golang/prometheus"
	PackagePrometheusAuto       = "github.com/prometheus/client_golang/prometheus/promauto"
	PackagePrometheusHTTP       = "github.com/prometheus/client_golang/prometheus/promhttp"
	PackagePrometheusCollectors = "github.com/prometheus/client_golang/prometheus/collectors"
	PackagePrometheusModel      = "github.com/prometheus/client_model/go"
	PackageProto                = "google.golang.org/protobuf/proto"
	PackageFnv                  = "hash/fnv"
	PackageSlices               = "slices"
	PackageAttributeOTEL        = "go.opentelemetry.io/otel/attribute"
	PackageTraceSDK             = "go.opentelemetry.io/otel/sdk/trace"
	PackageErrors               = "errors"
	PackageStrings              = "strings"
	PackageBytes                = "bytes"
	PackageSync                 = "sync"
	PackageSyncAtomic           = "sync/atomic"
	PackageMapHash              = "hash/maphash"
	PackageUUID                 = "github.com/google/uuid"
	PackageStdJSON              = "encoding/json"
	PackageReflect              = "reflect"
	PackageZeroLog              = "github.com/rs/zerolog"
	PackageMime                 = "mime"
	PackageMimeMultipart        = "mime/multipart"
	PackageNetTextproto         = "net/textproto"
	PackageURL                  = "net/url"
	PackageHTTP                 = "net/http"
	PackageTLS                  = "crypto/tls"
	PackageXML                  = "encoding/xml"
	PackageMsgpack              = "github.com/vmihailenco/msgpack/v5"
	PackageCBOR                 = "github.com/fxamacker/cbor/v2"
	PackageYAML                 = "gopkg.in/yaml.v3"
)

const (
	VarNameCtx  = "ctx"
	VarNameNext = "next"
	VarNameFtx  = "ftx"
)

const (
	jsonTagInline = ",inline"
	keyJSON       = "json"
	keyDumper     = "dumper"
	dumperHide    = "hide"
	typeString    = "string"
)
