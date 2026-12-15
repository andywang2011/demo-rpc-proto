// Package contract tests the validation rules and redaction declared in the
// .proto files, as a server using protovalidate will apply them.
package contract

import (
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	chatv1 "github.com/andywang2011/demo-rpc-proto/chat/v1"
	orderv1 "github.com/andywang2011/demo-rpc-proto/order/v1"
	productv1 "github.com/andywang2011/demo-rpc-proto/product/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

const uuid = "0b6f2a4e-9c1d-4f6a-8e2b-3c4d5e6f7a8b"

func TestValidationRules(t *testing.T) {
	v, err := protovalidate.New()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		msg   proto.Message
		valid bool
	}{
		{"order ok", &orderv1.CreateOrderRequest{RequestId: uuid, ProductId: 1, Quantity: 1}, true},
		{"order without request_id", &orderv1.CreateOrderRequest{ProductId: 1, Quantity: 1}, false},
		{"order request_id not a uuid", &orderv1.CreateOrderRequest{RequestId: "retry-1", ProductId: 1, Quantity: 1}, false},
		{"order product 0", &orderv1.CreateOrderRequest{RequestId: uuid, Quantity: 1}, false},
		{"order quantity 0", &orderv1.CreateOrderRequest{RequestId: uuid, ProductId: 1}, false},
		{"order quantity 1001", &orderv1.CreateOrderRequest{RequestId: uuid, ProductId: 1, Quantity: 1001}, false},
		{"get order empty id", &orderv1.GetOrderRequest{}, false},
		{"get order long id", &orderv1.GetOrderRequest{OrderId: strings.Repeat("x", 65)}, false},
		{"product ok, default language", &productv1.GetProductRequest{Id: 1}, true},
		{"product en-US", &productv1.GetProductRequest{Id: 1, LanguageCode: "en-US"}, true},
		{"product bad language", &productv1.GetProductRequest{Id: 1, LanguageCode: "english!"}, false},
		{"product id 0", &productv1.GetProductRequest{}, false},
		{"list default page", &productv1.ListProductsRequest{}, true},
		{"list page_size 101", &productv1.ListProductsRequest{PageSize: 101}, false},
		{"list negative page_size", &productv1.ListProductsRequest{PageSize: -1}, false},
		{"list huge page_token", &productv1.ListProductsRequest{PageToken: strings.Repeat("a", 513)}, false},
		{"friends ok", &chatv1.ListFriendsRequest{PageSize: 50, LanguageCode: "es"}, true},
		{"friends page_size 101", &chatv1.ListFriendsRequest{PageSize: 101}, false},
	}
	for _, tc := range cases {
		err := v.Validate(tc.msg)
		if (err == nil) != tc.valid {
			t.Errorf("%s: valid=%v err=%v", tc.name, tc.valid, err)
		}
	}
}

// Fields holding personal data carry debug_redact. Go's protobuf runtime does
// not act on the option when printing; servers read it to strip these fields
// from logs (demo-rpc-server does), so the annotation is the source of truth.
func TestPersonalDataMarkedDebugRedact(t *testing.T) {
	personal := map[proto.Message][]protoreflect.Name{
		&orderv1.Order{}: {"customer_id"},
		&chatv1.Friend{}: {"display_name"},
	}
	for msg, names := range personal {
		fields := msg.ProtoReflect().Descriptor().Fields()
		for _, n := range names {
			fd := fields.ByName(n)
			if fd == nil {
				t.Fatalf("%s.%s missing", msg.ProtoReflect().Descriptor().FullName(), n)
			}
			opts, _ := fd.Options().(*descriptorpb.FieldOptions)
			if !opts.GetDebugRedact() {
				t.Errorf("%s must be debug_redact", fd.FullName())
			}
		}
	}
}
