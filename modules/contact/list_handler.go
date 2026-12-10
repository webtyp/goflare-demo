package contact

import (
	"webtyp.com/router"
	"webtyp.com/json"
	"webtyp.com/orm"
)

func HandleList(db *orm.DB) router.HandlerFunc {
	return func(ctx router.Context) {
		ctx.SetHeader("Content-Type", "application/json")
		ctx.SetHeader("Access-Control-Allow-Origin", "*")

		qb := db.Query(&Contact{}).OrderBy("id").Desc()
		var list ContactList
		err := qb.ReadList(&list)
		if err != nil {
			ctx.WriteStatus(502)
			ctx.Write([]byte(`{"error":"db error"}`))
			return
		}
		// json.Encode(data model.Fielder, output any) — output: *[]byte | *string | io.Writer.
		// ContactList implementa model.FielderSlice → se serializa como array.
		var body []byte
		if err := json.Encode(&list, &body); err != nil {
			ctx.WriteStatus(500)
			ctx.Write([]byte(`{"error":"encode error"}`))
			return
		}
		ctx.WriteStatus(200)
		ctx.Write(body)
	}
}
