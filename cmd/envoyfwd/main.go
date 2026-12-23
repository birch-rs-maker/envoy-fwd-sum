package main
import ("encoding/json"; "fmt"; "os"; "strings")
func main() {
	raw, err := os.ReadFile(os.Args[1])
	if err != nil { os.Exit(1) }
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if len(out) == 0 || out[len(out)-1] != line { out = append(out, line) }
	}
	b, _ := json.Marshal(map[string]any{"routes": out})
	fmt.Println(string(b))
}