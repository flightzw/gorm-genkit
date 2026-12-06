package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gopkg.in/yaml.v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestGenerateRelations(t *testing.T) {
	for _, onlyModel := range []bool{true, false} {
		name := "query"
		if onlyModel {
			name = "model"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			dsn := filepath.Join(dir, "schema.db")
			db, err := gorm.Open(sqlite.Open(dsn))
			if err != nil {
				if strings.Contains(err.Error(), "CGO_ENABLED=0") {
					t.Skip("SQLite integration requires CGO")
				}
				t.Fatal(err)
			}
			for _, statement := range []string{
				"CREATE TABLE users (id integer PRIMARY KEY, tenant_id integer NOT NULL, name text NOT NULL, manager_id integer)",
				"CREATE TABLE orders (id integer PRIMARY KEY, tenant_id integer NOT NULL, user_id integer NOT NULL)",
				"CREATE TABLE profiles (id integer PRIMARY KEY, user_id integer NOT NULL)",
				"CREATE TABLE roles (id integer PRIMARY KEY, name text NOT NULL)",
				"CREATE TABLE user_roles (user_id integer, role_id integer, PRIMARY KEY (user_id, role_id))",
				"INSERT INTO users VALUES (1, 7, 'alice', NULL), (2, 7, 'bob', 1)",
				"INSERT INTO orders VALUES (3, 7, 1), (4, 8, 1)",
				"INSERT INTO profiles VALUES (5, 1)",
				"INSERT INTO roles VALUES (6, 'admin')",
				"INSERT INTO user_roles VALUES (1, 6)",
			} {
				if err := db.Exec(statement).Error; err != nil {
					t.Fatal(err)
				}
			}
			sqlDB, _ := db.DB()
			defer sqlDB.Close()
			// Fixture deliberately defines no foreign key constraints.
			for _, file := range []string{"go.mod", "go.sum"} {
				content, err := os.ReadFile(filepath.Join("..", "..", file))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(dir, file), strings.Replace(string(content), "module github.com/flightzw/gorm-genkit", "module example.com/generated", 1))
			}
			value := false
			relations := []config.RelationConfig{
				{Table: "users", Field: "Orders", Type: "hasMany", Target: "orders", ForeignKey: []string{"tenant_id", "user_id"}, References: []string{"tenant_id", "id"}},
				{Table: "orders", Field: "Buyer", Type: "belongsTo", Target: "users", ForeignKey: []string{"tenant_id", "user_id"}, References: []string{"tenant_id", "id"}},
				{Table: "users", Field: "Profile", Type: "hasOne", Target: "profiles", ForeignKey: []string{"user_id"}, References: []string{"id"}, JSONTag: "profile,omitempty"},
				{Table: "users", Field: "Roles", Type: "many2many", Target: "roles", ForeignKey: []string{"id"}, References: []string{"id"}, JoinTable: "user_roles", JoinForeignKey: []string{"user_id"}, JoinReferences: []string{"role_id"}, Pointer: &value},
				{Table: "users", Field: "Manager", Type: "belongsTo", Target: "users", ForeignKey: []string{"manager_id"}, References: []string{"id"}},
				{Table: "users", Field: "Team", Type: "hasMany", Target: "users", ForeignKey: []string{"manager_id"}, References: []string{"id"}},
				{Table: "roles", Field: "Users", Type: "many2many", Target: "users", ForeignKey: []string{"id"}, References: []string{"id"}, JoinTable: "user_roles", JoinForeignKey: []string{"role_id"}, JoinReferences: []string{"user_id"}},
				{Table: "profiles", Field: "Owner", Type: "belongsTo", Target: "users", ForeignKey: []string{"user_id"}, References: []string{"id"}, Pointer: &value},
			}
			params := &config.Config{DB: "sqlite", DSN: dsn, Tables: []string{"users", "orders", "profiles", "roles"}, OutPath: filepath.Join(dir, "query"), ModelPkgName: filepath.Join(dir, "model"), OnlyModel: onlyModel, WithDefaultQuery: true, WithQueryInterface: true, Relations: relations}
			generate := func(p *config.Config) error {
				t.Helper()
				content, err := yaml.Marshal(config.YAMLConfig{Version: "1", Database: p})
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(dir, "gen.yml")
				writeFile(t, path, string(content))
				return run([]string{"-c", path, "-envFile="})
			}
			if err := generate(params); err != nil {
				t.Fatal(err)
			}
			content, err := os.ReadFile(filepath.Join(dir, "model", "users.gen.go"))
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"[]*Order", "*Profile", "[]Role", "*User", "[]*User", "foreignKey:TenantID,UserID", "references:TenantID,ID", "joinForeignKey:UserID", "joinReferences:RoleID", `json:"profile,omitempty"`} {
				if !strings.Contains(string(content), want) {
					t.Fatalf("missing %q:\n%s", want, content)
				}
			}
			// Reverse declarations to exercise order-independent relation construction.
			for i, j := 0, len(params.Relations)-1; i < j; i, j = i+1, j-1 {
				params.Relations[i], params.Relations[j] = params.Relations[j], params.Relations[i]
			}
			if err := generate(params); err != nil {
				t.Fatal(err)
			}
			runtimeTest := `package generated_test
import (
 "testing"
 "gorm.io/driver/sqlite"
 "gorm.io/gorm"
 "example.com/generated/model"
)
func TestPreload(t *testing.T) {
 db,err:=gorm.Open(sqlite.Open("schema.db"));if err!=nil{t.Fatal(err)}
 var u model.User
 if err:=db.Preload("Orders").Preload("Profile").Preload("Roles").Preload("Team").First(&u,1).Error;err!=nil{t.Fatal(err)}
 if len(u.Orders)!=1 || u.Orders[0].ID!=3 || u.Profile==nil || u.Profile.ID!=5 || len(u.Roles)!=1 || u.Roles[0].ID!=6 || len(u.Team)!=1 || u.Team[0].ID!=2 {t.Fatalf("unexpected user associations: %+v",u)}
 var o model.Order
 if err:=db.Preload("Buyer").First(&o,3).Error;err!=nil{t.Fatal(err)}
 if o.Buyer==nil || o.Buyer.ID!=1{t.Fatalf("buyer: %+v",o)}
 var child model.User
 if err:=db.Preload("Manager").First(&child,2).Error;err!=nil{t.Fatal(err)}
 if child.Manager==nil || child.Manager.ID!=1{t.Fatalf("manager: %+v",child)}
 var role model.Role
 if err:=db.Preload("Users").First(&role,6).Error;err!=nil{t.Fatal(err)}
 if len(role.Users)!=1 || role.Users[0].ID!=1{t.Fatalf("role users: %+v",role)}
 var profile model.Profile
 if err:=db.Preload("Owner").First(&profile,5).Error;err!=nil{t.Fatal(err)}
 if profile.Owner.ID!=1{t.Fatalf("value owner: %+v",profile)}
}
`
			writeFile(t, filepath.Join(dir, "relations_test.go"), runtimeTest)
			if !onlyModel {
				writeFile(t, filepath.Join(dir, "query_test.go"), `package generated_test
import (
 "context"
 "testing"
 "gorm.io/driver/sqlite"
 "gorm.io/gorm"
 "example.com/generated/query"
)
func TestQueryPreload(t *testing.T){
 db,err:=gorm.Open(sqlite.Open("schema.db"));if err!=nil{t.Fatal(err)}
 q:=query.Use(db)
 u,err:=q.User.WithContext(context.Background()).Preload(q.User.Orders,q.User.Roles,q.User.Team).Where(q.User.ID.Eq(1)).First()
 if err!=nil{t.Fatal(err)}
 if len(u.Orders)!=1 || len(u.Roles)!=1 || len(u.Team)!=1{t.Fatalf("query associations: %+v",u)}
}
`)
			}
			cmd := exec.Command("go", "test", "-mod=readonly", "./...")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOPROXY=off", "GOWORK=off")
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("generated runtime tests: %v\n%s", err, output)
			}
			// Schema-dependent validation must fail before writing any output.
			for _, tc := range []struct {
				name   string
				change func(*config.RelationConfig)
				want   string
			}{
				{"scope", func(r *config.RelationConfig) { r.Target = "unselected" }, "outside the generation scope"},
				{"missing source", func(r *config.RelationConfig) { r.Table = "unselected" }, "outside the generation scope"},
				{"column", func(r *config.RelationConfig) { r.ForeignKey = []string{"missing"} }, "does not exist"},
				{"conflict", func(r *config.RelationConfig) { r.Field = "Name" }, "conflicts"},
				{"query session", func(r *config.RelationConfig) { r.Field = "Session" }, "conflicts"},
				{"query preload", func(r *config.RelationConfig) { r.Field = "Preload" }, "conflicts"},
				{"query paging", func(r *config.RelationConfig) { r.Field = "FindByPage" }, "conflicts"},
				{"missing join", func(r *config.RelationConfig) {
					r.Type = "many2many"
					r.ForeignKey = []string{"id"}
					r.JoinTable = "absent"
					r.JoinForeignKey = []string{"user_id"}
					r.JoinReferences = []string{"role_id"}
				}, "joinTable"},
				{"join column", func(r *config.RelationConfig) {
					r.Type = "many2many"
					r.ForeignKey = []string{"id"}
					r.JoinTable = "user_roles"
					r.JoinForeignKey = []string{"missing"}
					r.JoinReferences = []string{"role_id"}
				}, "joinForeignKey"},
			} {
				p := *params
				p.WithoutContext = true
				r := config.RelationConfig{Table: "users", Field: "Related", Type: "hasMany", Target: "orders", ForeignKey: []string{"user_id"}, References: []string{"id"}}
				tc.change(&r)
				p.Relations = []config.RelationConfig{r}
				p.OutPath = filepath.Join(dir, tc.name, "query")
				p.ModelPkgName = filepath.Join(dir, tc.name, "model")
				err := generate(&p)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("%s: want %q, got %v", tc.name, tc.want, err)
				}
				if _, err := os.Stat(p.ModelPkgName); !os.IsNotExist(err) {
					t.Fatalf("%s: unexpected output: %v", tc.name, err)
				}
			}
		})
	}
}
