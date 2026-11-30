package files

// func MoveFiles(base string, moves []types.Move, events chan<- any, quit <-chan struct{}) {
// 	for _, file := range moves {
// 		if shouldQuit(quit) {
// 			return
// 		}
// 		from := filepath.Join(base, file.From)
// 		to := filepath.Join(base, file.To)
// 		fmt.Printf("MOVE from %q\n       to %q\n\n", from, to)
// 		if filepath.Dir(from) != filepath.Dir(to) {
// 			err := os.MkdirAll(filepath.Dir(to), 0755)
// 			if err != nil {
// 				events <- err
// 				return
// 			}
// 		}
// 		err := os.Rename(from, to)
// 		if err != nil {
// 			events <- err
// 			return
// 		}
// 	}
// 	events <- types.FilesMoved{Base: base}
// }
