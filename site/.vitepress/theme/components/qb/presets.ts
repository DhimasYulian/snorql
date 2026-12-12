// Example schemas shared by the playground and the query builder.
export const BLOG = `{
  "name": "article",
  "maxLimit": 100,
  "defaultLimit": 25,
  "fields": {
    "id":        { "type": "int", "select": true },
    "title":     { "type": "string", "filter": ["$eq", "$contains", "$containsi", "$startsWith", "$startsWithi", "$endsWithi", "$in"], "sort": true, "select": true },
    "views":     { "type": "int", "filter": ["$eq", "$gt", "$gte", "$lt", "$between"], "sort": true, "select": true, "aggregate": true },
    "status":    { "type": "string", "filter": ["$eq", "$ne", "$in"], "sort": true, "select": true, "group": true },
    "published": { "type": "bool", "filter": ["$eq"] },
    "deletedAt": { "type": "date", "filter": ["$null", "$notNull"] },
    "createdAt": { "type": "date", "filter": ["$gt", "$lt", "$between"], "sort": true, "select": true }
  },
  "relations": {
    "author": {
      "depth": 2,
      "fields": { "name": { "type": "string", "filter": ["$eq", "$containsi"], "sort": true, "select": true } },
      "relations": {
        "profile": { "depth": 2, "fields": { "bio": { "type": "string", "select": true } } }
      }
    }
  }
}`
export const SHOP = `{
  "name": "product",
  "maxLimit": 50,
  "fields": {
    "name":     { "type": "string", "filter": ["$eq", "$containsi"], "sort": true, "select": true },
    "price":    { "type": "number", "filter": ["$gt", "$gte", "$lt", "$between"], "sort": true, "select": true, "aggregate": true },
    "stock":    { "type": "int", "filter": ["$eq", "$gt"], "sort": true },
    "category": { "type": "string", "filter": ["$eq", "$in"], "select": true, "group": true },
    "inStock":  { "type": "bool", "filter": ["$eq"] }
  },
  "relations": {
    "brand": { "depth": 1, "fields": { "title": { "type": "string", "filter": ["$eq"], "select": true } } }
  }
}`
