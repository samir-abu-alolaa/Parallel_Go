# Assignment 2

Samir Abu Alolaa (sa225sh)

Zuheir Hani (zh222dq)

### För att köra programmet:

cd Ass2/main

floyd_warshall.go:
* "go run floyd_warshall.go.go"

concurrent_quicksort.go:
* "go run concurrent_quicksort.go"


## Uppgift 1
### Describe your implementation (focused on the concurrency) in the report

Jag har implementerat concurrent quicksort i Go med hjälp av kanaler och gorutiner baserat på den struktur som diskuterades i föreläsningen. I föreläsningen används en delad job queue och ett begränsat antal trådar som arbetar parallellt. 

I min lösning har jag ersatt kön med en kanal vilket i sin tur är ett sätt i Go att synkronisera och kommunicera mellan gorutiner. Jag skickar sorteringsuppgifter som "(lo, hi)" i kanalen till ett fast antal trådar. Antalet trådar styrs av “threadAmount := 2”. Det följer föreläsningens idé om att begränsa antalet parallella trådar, likt hur föreläsningen använde “self.nt” trådar i Python. 

Varje gång en tråd gör en partition, skickar den två nya deluppgifter (vänster och höger partition) tillbaka till kanalen. Jag använder även "sync.WaitGroup" för att hantera när alla jobb är klara och blockera tills hela sorteringen är färdig. Detta är som föreläsningens användning av semaforer och räknare för att kontrollera när systemet är klart.

### Can you beat a serial Quicksort?

I mina tester var concurrent versionen långsammare än den seriella, även vid listor upp till 10 miljoner element. Detta beror på att gorutiner och kanaler skapar en extra overhead, och att jag bara använde två trådar "threadCount := 2". Om man istället använder fler kärnor och testar med ännu större listor kan concurrent versionen bli snabbare än den seriella, särskilt om antalet trådar anpassas till datorns CPU.


## Uppgift 2

### How did I intretuced concurrency in the algorithm?

Jag valde att placera mina gorutiner i den andra for-loopen. Anledningen till detta var att maximera arbetsbelastningen för varje gorutin. Med denna placering hanterar varje enskild gorutin en startnod i och testar alla möjliga slutnoder j via en mellannod k. Därför kan man skapa ett antal gorutiner motsvarande antalet noder i grafen (g.vertex), vilket gör det möjligt att utforska alla noder parallellt. Detta ger maximal parallellism. Sammanfattningsvis ansvarar varje gorutin för att beräkna de kortaste vägarna från nod i till alla mål-noder j via nod k.

Metoden används för att representera avstånd i en tabell, där den första raden på x-axeln representerar noder och den första kolumnen på y-axeln representerar noder. Det blir enkelt att se kostnaden mellan två noder genom att identifiera var de möts.

Having the go rutin after the i loop vs having it after the k loop. After the i is the better aprouch as i explaind in the beining for each k mellan node will have multible go rutin to find the distance matrix while after the k will lead into less sufficent kod which will have on go rutin for each k and which will make the lonly go routin need to go throgh the i and j loops instead of dividing the work amoung the go rotuins
