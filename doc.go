// Package amer is a generic backend a project imports to add its own Go code:
//
//	func main() {
//		app := amer.New(amer.Options{WorkDir: "data", Port: 3000,
//			Auth: amer.Auth{Demo: true}, // development, built with -tags authdemo
//		})
//		app.Function("hello", func(w http.ResponseWriter, _ *http.Request) error {
//			_, err := io.WriteString(w, "hello")
//			return err
//		})
//		app.FunctionAt("greet", "GET /greet/{name}", func(w http.ResponseWriter, r *http.Request) error {
//			_, err := io.WriteString(w, "hello "+r.PathValue("name"))
//			return err
//		})
//		app.Hook(amer.Hook{Table: "items", Before: func(_ *amer.Tx, c *amer.Change) error {
//			if c.Op == amer.Delete {
//				return &amer.Refusal{Code: "locked"}
//			}
//			return nil
//		}})
//		if err := app.Run(context.Background()); err != nil {
//			log.Fatal(err)
//		}
//	}
package amer
