package task2

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func WebFetcher(url string, ch chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	durasiRandom := rand.Intn(3) + 1

	time.Sleep(time.Duration(durasiRandom) * time.Second)

	ch <- fmt.Sprintf("Fetched : %s", url)

}
