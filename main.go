package main

import (
    "fmt"
    "sync"
)

func main() {
    var counter int
    var wg sync.WaitGroup
    
    // Без мьютекса - возникает состояние гонки (race condition)
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            // Эта операция не атомарна!
            // Может произойти:
            // 1. Прочитать значение
            // 2. Увеличить значение
            // 3. Записать значение
            // Между этими шагами другие горутины могут изменить counter
            counter++
        }()
    }
    
    wg.Wait()
    fmt.Printf("Counter without mutex: %d (should be 1000)\n", counter)
    // Результат будет непредсказуемым!
}