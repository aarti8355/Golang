package main

// Alllows multiple readers but one writer at a time
import (
	"fmt"
	"sync"
	"time"
)

var price = 100
var rwMu sync.RWMutex

func readPrice(wg *sync.WaitGroup, id int){
	defer wg.Done()
	rwMu.RLock() // Read Lock - many can read
	fmt.Printf("Reader %d:Price is %d\n",id,price)
	time.Sleep(500 * time.Millisecond)
	rwMu.RUnlock()
}

func updatePrice(newPrice int,wg *sync.WaitGroup){
  defer wg.Done()
  rwMu.Lock() // writer lock - exclusive success
  fmt.Println("Updating price is",newPrice)
  time.Sleep(1 * time.Second)
  price = newPrice
  rwMu.Unlock()
}
func main(){
  var wg sync.WaitGroup

  // start some reader goroutine
  for i:=1 ;i<= 5;i++{
	wg.Add(1)
	go readPrice(&wg,i)
  }

  // start a writer goroutine to update the price
  wg.Add(1)
  go updatePrice(200,&wg)

  // wait for all goroutines to finish
   wg.Wait()

   // after updting 
   for i:=1;i<= 3;i++{
	wg.Add(1)
	go readPrice(&wg,i)
   }
   wg.Wait()
}