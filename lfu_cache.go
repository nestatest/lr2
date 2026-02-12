package main
import (
"bufio"
"fmt"
"os"
"strconv"
"strings"
)
const (
MAX_LFU_CACHES = 50
MAX_KEY_LENGTH = 256
MAX_VALUE_LENGTH = 512
)
type LFUNode struct {
key string

value string

frequency int
prev *LFUNode

next *LFUNode

}
type FrequencyList struct {
frequency int
head *LFUNode

tail *LFUNode

prev *FrequencyList

next *FrequencyList

}

type LFUCache struct {
name string

capacity int
size int

freqHead *FrequencyList
freqTail *FrequencyList
}
var (
	lfuCaches     [MAX_LFU_CACHES]*LFUCache
	lfuCacheCount int
)
func initLFUCacheSystem() {
lfuCacheCount = 0
for i := 0; i < MAX_LFU_CACHES; i++ {
lfuCaches[i] = nil
}
}
func createLFUNode(key, value string) *LFUNode {
return &LFUNode{
key: key,

value: value,

frequency: 1,
}
}
func createFrequencyList(freq int) *FrequencyList {
return &FrequencyList{
frequency: freq,
}
}
func addNodeToFrequencyList(fl *FrequencyList, node *LFUNode) {
node.next = fl.head
node.prev = nil
if fl.head != nil {
fl.head.prev = node
}

fl.head = node
if fl.tail == nil {
fl.tail = node
}
}
func removeNodeFromFrequencyList(fl *FrequencyList, node *LFUNode) {
if node.prev != nil {
node.prev.next = node.next
} else {
fl.head = node.next
}
if node.next != nil {
node.next.prev = node.prev
} else {
fl.tail = node.prev
}
node.prev = nil
node.next = nil
}
func isFrequencyListEmpty(fl *FrequencyList) bool {
return fl.head == nil
}
func findNodeByKey(cache *LFUCache, key string) *LFUNode {
currentFreq := cache.freqHead
for currentFreq != nil {
current := currentFreq.head
for current != nil {
if current.key == key {
return current
}
current = current.next
}
currentFreq = currentFreq.next
}
return nil
}

func updateFrequency(cache *LFUCache, node *LFUNode) {
oldFreq := node.frequency
newFreq := oldFreq + 1
currentFreqList := cache.freqHead
for currentFreqList != nil && currentFreqList.frequency != oldFreq {
currentFreqList = currentFreqList.next
}
if currentFreqList == nil {
return
}
removeNodeFromFrequencyList(currentFreqList, node)
var newFreqList *FrequencyList
temp := cache.freqHead
for temp != nil {
if temp.frequency == newFreq {
newFreqList = temp
break
}
temp = temp.next
}
if newFreqList == nil {
newFreqList = createFrequencyList(newFreq)
if cache.freqHead == nil {
cache.freqHead = newFreqList
cache.freqTail = newFreqList
} else {
var prev *FrequencyList
curr := cache.freqHead
for curr != nil && curr.frequency < newFreq {
prev = curr
curr = curr.next
}

if prev == nil {
newFreqList.next = cache.freqHead
cache.freqHead.prev = newFreqList
cache.freqHead = newFreqList
} else if curr == nil {
prev.next = newFreqList
newFreqList.prev = prev
cache.freqTail = newFreqList
} else {
prev.next = newFreqList
newFreqList.prev = prev
newFreqList.next = curr
curr.prev = newFreqList
}
}
}
addNodeToFrequencyList(newFreqList, node)
node.frequency = newFreq
if isFrequencyListEmpty(currentFreqList) {
if currentFreqList.prev != nil {
currentFreqList.prev.next = currentFreqList.next
} else {
cache.freqHead = currentFreqList.next
}
if currentFreqList.next != nil {
currentFreqList.next.prev = currentFreqList.prev
} else {
cache.freqTail = currentFreqList.prev
}
}
}
func removeLFUNode(cache *LFUCache) {
if cache.size == 0 {
return
}
	minFreqList := cache.freqHead
	if minFreqList == nil {
		return
	}
nodeToRemove := minFreqList.tail
if nodeToRemove == nil {
return
}
removeNodeFromFrequencyList(minFreqList, nodeToRemove)
if isFrequencyListEmpty(minFreqList) {
if minFreqList.prev != nil {
minFreqList.prev.next = minFreqList.next
} else {
cache.freqHead = minFreqList.next
}
if minFreqList.next != nil {
minFreqList.next.prev = minFreqList.prev
} else {
cache.freqTail = minFreqList.prev
}
	}
	cache.size--
}
func createLFUCache(name string, capacity int) *LFUCache {
if lfuCacheCount >= MAX_LFU_CACHES {
fmt.Println("Достигнуто максимальное количество LFU кэшей")
return nil
}
cache := &LFUCache{
name:

name,

capacity: capacity,
size:

0,

	}
	lfuCaches[lfuCacheCount] = cache
	lfuCacheCount++
	fmt.Printf("LFU кэш '%s' создан с емкостью %d\n", name, capacity)
return cache
}
func findLFUCache(name string) *LFUCache {
for i := 0; i < lfuCacheCount; i++ {
if lfuCaches[i] != nil && lfuCaches[i].name == name {
return lfuCaches[i]
}
}
return nil
}
func removeLFUCache(name string) {
for i := 0; i < lfuCacheCount; i++ {
if lfuCaches[i] != nil && lfuCaches[i].name == name {
cache := lfuCaches[i]
current := cache.freqHead
for current != nil {
next := current.next
current = next
}
lfuCaches[i] = nil
for j := i; j < lfuCacheCount-1; j++ {
lfuCaches[j] = lfuCaches[j+1]
}
	lfuCacheCount--
	fmt.Printf("LFU кэш '%s' удален\n", name)
return
}
}
fmt.Printf("LFU кэш '%s' не найден\n", name)
}
func lfuCacheSet(cache *LFUCache, key, value string) {
if cache.capacity == 0 {
return
}

existingNode := findNodeByKey(cache, key)
if existingNode != nil {
existingNode.value = value
updateFrequency(cache, existingNode)
return
}
if cache.size >= cache.capacity {
removeLFUNode(cache)
}
newNode := createLFUNode(key, value)
var freqList1 *FrequencyList
if cache.freqHead != nil && cache.freqHead.frequency == 1 {
freqList1 = cache.freqHead
} else {
freqList1 = createFrequencyList(1)
freqList1.next = cache.freqHead
if cache.freqHead != nil {
cache.freqHead.prev = freqList1
}
cache.freqHead = freqList1
if cache.freqTail == nil {
cache.freqTail = freqList1
}
}
addNodeToFrequencyList(freqList1, newNode)
cache.size++
}
func lfuCacheGet(cache *LFUCache, key string) string {
if cache.capacity == 0 {
return ""
}
node := findNodeByKey(cache, key)
if node == nil {
return ""

}
updateFrequency(cache, node)
return node.value
}
func lfuCachePrint(cache *LFUCache) {
fmt.Printf("LFU кэш: %s\n", cache.name)
fmt.Printf("Емкость: %d, Размер: %d\n", cache.capacity, cache.size)
fmt.Println("Содержимое (по возрастанию частоты):")
currentFreq := cache.freqHead
for currentFreq != nil {
fmt.Printf(" Частота %d:\n", currentFreq.frequency)
current := currentFreq.head
for current != nil {
	fmt.Printf("  %s -> %s", current.key, current.value)
	if current.next != nil {
fmt.Print(", ")
}
fmt.Println()
current = current.next
}
currentFreq = currentFreq.next
}
if cache.size == 0 {
fmt.Println(" (пусто)")
}
fmt.Println("--------------------")
}
func lfuCacheSize(cache *LFUCache) int {
return cache.size
}
func executeLFUCacheCommand(command string) {
parts := strings.Fields(command)
if len(parts) == 0 {
return
}

switch parts[0] {
case "LCREATE":
if len(parts) >= 3 {
name := parts[1]
capacity, err := strconv.Atoi(parts[2])
if err == nil {
if createLFUCache(name, capacity) != nil {
fmt.Printf("LFU кэш '%s' создан\n", name)
}
}
}
case "LSET":
if len(parts) >= 4 {
name := parts[1]
key := strings.Trim(parts[2], "\"")
value := strings.Trim(parts[3], "\"")
cache := findLFUCache(name)
if cache != nil {
lfuCacheSet(cache, key, value)
fmt.Println("Успешно!")
} else {
fmt.Printf("LFU кэш '%s' не найден\n", name)
}
}
case "LGET":
if len(parts) >= 3 {
name := parts[1]
key := strings.Trim(parts[2], "\"")
cache := findLFUCache(name)
if cache != nil {
result := lfuCacheGet(cache, key)
if result != "" {
fmt.Printf("Найдено: %s\n", result)
} else {
fmt.Println("-1")
}
} else {
fmt.Printf("LFU кэш '%s' не найден\n", name)
}
}

case "LPRINT":
if len(parts) >= 2 {
name := parts[1]
cache := findLFUCache(name)
if cache != nil {
lfuCachePrint(cache)
} else {
fmt.Printf("LFU кэш '%s' не найден\n", name)
}
}
case "LDELETE":
if len(parts) >= 2 {
name := parts[1]
removeLFUCache(name)
}
case "LSIZE":
if len(parts) >= 2 {
name := parts[1]
cache := findLFUCache(name)
if cache != nil {
fmt.Printf("Размер: %d/%d\n", lfuCacheSize(cache), cache.capacity)
} else {
fmt.Printf("LFU кэш '%s' не найден\n", name)
}
}
case "HELP":
fmt.Println("Доступные команды LFU кэша:")
fmt.Println(" LCREATE <name> <capacity>")
fmt.Println(" LSET <cache> <key> <value>")
fmt.Println(" LGET <cache> <key>")
fmt.Println(" LPRINT <cache>")
fmt.Println(" LDELETE <cache>")
fmt.Println(" LSIZE <cache>")
fmt.Println(" HELP - показать справку")
fmt.Println(" QUIT - выйти")
default:
fmt.Println("Неизвестная команда LFU кэша. Введите HELP для справки.")
}
}
func main() {
	initLFUCacheSystem()
	fmt.Println("=== Система LFU кэша ===")
	fmt.Println("Введите команды (или 'quit' для выхода):")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("LFU> ")
		if !scanner.Scan() {
			break
		}
		command := strings.TrimSpace(scanner.Text())
		if command == "quit" || command == "exit" {
			break
		}
		executeLFUCacheCommand(command)
	}
}

