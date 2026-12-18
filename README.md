# go128-regexpiter-example

An example of the **iterator methods of `regexp.Regexp`**, added in Go 1.28
(golang/go#61902).

`All`, `AllString`, `AllSubmatch`, `AllStringSubmatch` (and their `Index`
variants) return `iter.Seq` values that match the input incrementally, and
`SplitSeq` is the iterator version of `Split`. Unlike `FindAll*`, nothing is
collected up front, and breaking out of the loop stops matching.

```go
for m := range re.AllStringSubmatch(text) {
	fmt.Println(m[1], m[2])
}
```

```sh
go run .
# => user=alice domain=example
# => user=bob domain=golang
# => user=carol domain=test
# => first: alice@example.com
# => "a"
# => "b"
# => "c"
# => "d"
```
