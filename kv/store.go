package kv

type Command struct {
	Key   string
	Value string
}

type Store map[string]string

func (s Store) Apply(command Command) { s[command.Key] = command.Value }
