package lint

import "github.com/quasilyte/go-ruleguard/dsl"

func FixedSQL(m dsl.Matcher) {
	const advice = "Keep the SQL fixed and send values separately."

	m.Match(
		`$_.Exec($ctx, $sql, $*_)`,
		`$_.Query($ctx, $sql, $*_)`,
		`$_.QueryRow($ctx, $sql, $*_)`,
		`$_.Prepare($ctx, $_, $sql)`,
		`$_.ExecContext($ctx, $sql, $*_)`,
		`$_.QueryContext($ctx, $sql, $*_)`,
		`$_.QueryRowContext($ctx, $sql, $*_)`,
		`$_.PrepareContext($ctx, $sql)`,
	).
		Where(m["ctx"].Type.Is("context.Context") && !m["sql"].Const).
		At(m["sql"]).
		Report(advice)

	m.Match(`$_.Queue($sql, $*_)`).
		Where(m["sql"].Type.Is("string") && !m["sql"].Const).
		At(m["sql"]).
		Report(advice)
}
