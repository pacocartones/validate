F=internal/validators/validators.go
cp "$F" /tmp/orig.go
n=0
for m in "case float32, float64:" "case string, float64:" "case string, float32:" "default:"; do
  sed "s/case string, float32, float64:/$m/" /tmp/orig.go > "$F"
  if cmp -s "$F" /tmp/orig.go; then printf '%s\tno guard here\n' "$m"; continue; fi
  if ! go vet ./internal/validators >/dev/null 2>&1; then printf '%s\tdoes not build\n' "$m"; continue; fi
  if go test -count=1 -run '^TestIntEqual_FractionalValue$' . > /tmp/m.txt 2>&1; then r=SURVIVED; else r="caught: $(grep -E 'User Msg|^panic:|Error Pos' /tmp/m.txt | grep -oE 'int_eq.*|form .*|json .*|panic:.*|go:[0-9]+' | tr '\n' ';' | sed 's/0xc[0-9a-f]*/PTR/g' | cut -c1-400)"; fi
  printf '%s\t%s\n' "$m" "$r"
done
cp /tmp/orig.go "$F"
