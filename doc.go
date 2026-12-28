// Package amer is a generic backend a project imports to add its own Go code:
//
//	func main() {
//		app := amer.New(amer.Options{WorkDir: "data", Port: 3000,
//			Auth: amer.Auth{Demo: true}, // development, built with -tags authdemo
//		})
//		app.Function("hello", func(w http.ResponseWriter, r *http.Request) error {
//			caller, err := amer.CallerOf(r) // a visitor, or a user with their ID and Roles
//			if err != nil {
//				return err
//			}
//			_, err = io.WriteString(w, "hello "+caller.ID)
//			return err
//		})
//		app.FunctionAt("greet", "GET /greet/{name}", func(w http.ResponseWriter, r *http.Request) error {
//			_, err := io.WriteString(w, "hello "+r.PathValue("name"))
//			return err
//		})
//		app.Job(amer.Job{Name: "tidy", Every: time.Hour, Run: func(ctx context.Context, run *amer.JobRun) error {
//			run.Tell("reading", 0, 0)
//			return nil
//		}})
//		app.Hook(amer.Hook{Table: "items", Before: func(_ *amer.Tx, c *amer.Change) error {
//			if c.Op == amer.Delete && (c.Author == nil || !c.Author.Administrator) {
//				return &amer.Refusal{Code: "locked"}
//			}
//			return nil
//		}})
//		if err := app.Run(context.Background()); err != nil {
//			log.Fatal(err)
//		}
//	}
package amer
