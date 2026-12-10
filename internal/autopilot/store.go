package autopilot

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "time"
)

const Schema = "CREATE TABLE IF NOT EXISTS autopilot_state (account TEXT PRIMARY KEY, body TEXT NOT NULL)"
const GlobalSchema = "CREATE TABLE IF NOT EXISTS autopilot_global_budget (kind TEXT PRIMARY KEY, next INTEGER NOT NULL)"
const DoctorSchema = "CREATE TABLE IF NOT EXISTS autopilot_doctor_usage (at INTEGER PRIMARY KEY)"
const maxStateBytes = 512 << 10

// Store reuses the account's profile SQLite database. A single transactional
// row includes settings, cursor, incidents and audit; partial state cannot commit.
type Store struct { DB *sql.DB }
type queryer interface {
 QueryRowContext(context.Context,string,...any)*sql.Row
}
func load(ctx context.Context,q queryer,account string)(State,error){
 if !documentPattern.MatchString(account){return State{},errors.New("matching account required")}
 var b string
 e:=q.QueryRowContext(ctx,"SELECT body FROM autopilot_state WHERE account=?",account).Scan(&b)
 if errors.Is(e,sql.ErrNoRows){return New(),nil}
 if e!=nil{return State{},e}
 var s State
 if len(b)>maxStateBytes||json.Unmarshal([]byte(b),&s)!=nil||s.Version!=Version||s.Settings.Validate()!=nil||len(s.Incidents)>MaxIncidents||len(s.Audit)>MaxAudit||!s.ValidJobs()||!s.ValidProposals()||!s.ValidFixtures(){return State{},errors.New("Autopilot state unavailable")}
 return s,nil
}
func (s Store) Read(ctx context.Context,account string)(State,error){return load(ctx,s.DB,account)}
func (s Store) change(ctx context.Context,account string,fn func(*State)(bool,error))(State,error){
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return State{},e};defer tx.Rollback()
 state,e:=load(ctx,tx,account);if e!=nil{return State{},e}
 changed,e:=fn(&state);if e!=nil{return State{},e}
 if !changed{return state,nil}
 if !state.ValidJobs()||!state.ValidProposals()||!state.ValidFixtures(){return State{},errors.New("invalid repair state")}
 b,e:=json.Marshal(state);if e!=nil||len(b)>maxStateBytes{return State{},errors.New("Autopilot state limit exceeded")}
 // No eviction of another account. An existing profile can be reused
 // for a bounded number of accounts; history is never silently discarded.
 var exists,n int
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM autopilot_state WHERE account=?),(SELECT COUNT(*) FROM autopilot_state)",account).Scan(&exists,&n);e!=nil{return State{},e}
 if exists==0&&n>=16{return State{},errors.New("Autopilot account storage limit reached")}
 if _,e=tx.ExecContext(ctx,"INSERT INTO autopilot_state(account,body) VALUES(?,?) ON CONFLICT(account) DO UPDATE SET body=excluded.body",account,string(b));e!=nil{return State{},e}
 if e=tx.Commit();e!=nil{return State{},e};return state,nil
}
func (s Store) Configure(ctx context.Context,account string,expected uint64,c Settings,now time.Time)(State,error){
 return s.change(ctx,account,func(v *State)(bool,error){
  before:=v.Revision
  if e:=v.Configure(expected,c,now);e!=nil{return false,e}
  return v.Revision!=before,nil
 })
}
func (s Store) Observe(ctx context.Context,account string,now time.Time,rows []Observation)(State,error){
 return s.change(ctx,account,func(v *State)(bool,error){return v.Apply(now,rows),nil})
}

 // Update serializes a pure local job-state transition against the exact
 // observed state revision. Network and registry work stays outside the DB lock.
func(s Store) Update(ctx context.Context,account string,expected uint64,fn func(*State)(bool,error))(State,error){
 return s.change(ctx,account,func(v *State)(bool,error){
  if v.Revision!=expected{return false,errors.New("Autopilot state revision changed")}
  return fn(v)
 })
}

 // ReserveGlobal is called against the default profile DB for a durable
 // deployment-wide budget. A consumed reservation is never refunded on crash.
func(s Store) ReserveGlobal(ctx context.Context,kind string,now time.Time)(bool,error){
 var spacing time.Duration
 switch kind{case "probe":spacing=5*time.Minute;case "capture":spacing=30*time.Minute;case "doctor":spacing=15*time.Minute;case "github","registry":spacing=30*time.Minute;default:return false,errors.New("invalid budget kind")}
 res,e:=s.DB.ExecContext(ctx,"INSERT INTO autopilot_global_budget(kind,next) VALUES(?,?) ON CONFLICT(kind) DO UPDATE SET next=excluded.next WHERE autopilot_global_budget.next<=?",kind,now.Add(spacing).UnixMilli(),now.UnixMilli())
 if e!=nil{return false,e};n,e:=res.RowsAffected();return n==1,e
}

func(s Store) ReserveDoctor(ctx context.Context,limit int,now time.Time)(bool,error){
 if limit<1||limit>1000{return false,errors.New("invalid Doctor daily limit")}
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return false,e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"DELETE FROM autopilot_doctor_usage WHERE at<=?",now.Add(-24*time.Hour).UnixMilli());e!=nil{return false,e}
 var count int;if e=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM autopilot_doctor_usage").Scan(&count);e!=nil{return false,e}
 if count>=limit{return false,nil}
 if _,e=tx.ExecContext(ctx,"INSERT INTO autopilot_doctor_usage(at) VALUES(?)",now.UnixMilli());e!=nil{return false,e}
 if e=tx.Commit();e!=nil{return false,e};return true,nil
}

// DeferGlobal extends the existing durable shared budget after an upstream
// outage or throttle. It never shortens an existing reservation.
func(s Store) DeferGlobal(ctx context.Context,kind string,until time.Time)error{
 switch kind{case "probe","capture","doctor","github","registry":default:return errors.New("invalid budget kind")}
 if until.IsZero(){return errors.New("invalid cooldown")}
 _,e:=s.DB.ExecContext(ctx,"INSERT INTO autopilot_global_budget(kind,next) VALUES(?,?) ON CONFLICT(kind) DO UPDATE SET next=MAX(autopilot_global_budget.next,excluded.next)",kind,until.UnixMilli())
 return e
}
