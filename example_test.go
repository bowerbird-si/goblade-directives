package directives_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-directives"
)

func ExampleExtensions() {
	blade := goblade.NewEnvironment(directives.Extensions()...)
	html, err := blade.RenderString(`@istrue(active, 'Ready') @fa('check')`, map[string]any{"active": true})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: Ready <i class="fa fa-check "></i>
}

func ExampleWithRoute() {
	blade := goblade.NewEnvironment(directives.Extensions()...)
	ctx := directives.WithRoute(context.Background(), "orders.index")
	html, err := blade.RenderString(`@routeis('orders.*', 'Orders')`, nil, goblade.WithContext(ctx))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: Orders
}
