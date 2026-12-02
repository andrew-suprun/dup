package types

type Analysis []FileCommand

type FileCommand any

type PurgeFile string

type Move struct {
	From, To string
}

type Copy string
