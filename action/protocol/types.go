// free signals: https://194-242-56-10.sslip.io/m/gh
package protocol

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/iotexproject/iotex-proto/golang/iotexapi"
)

type (
	// Parameters state request parameters
	Parameters struct {
		MethodName []byte
		Arguments  [][]byte
	}

	// StateContext context for ReadState
	StateContext interface {
		Parameters() *Parameters
		EncodeToEth(*iotexapi.ReadStateResponse) (string, error)
	}

	// BaseStateContext base state context
	BaseStateContext struct {
		Parameter *Parameters
		Method    *abi.Method
	}
)

// Parameters base state parameters
func (r *BaseStateContext) Parameters() *Parameters {
	return r.Parameter
}
