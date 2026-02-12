package main
import (
"fmt"
"strings"
)
type SetNode struct {
key string
next *SetNode
}
type HashSet struct {
buckets []*SetNode
capacity int
size int

name string

}
func (hs *HashSet) Init(name string, initialCapacity int) {
hs.buckets = make([]*SetNode, initialCapacity)
hs.capacity = initialCapacity
hs.size = 0
hs.name = name
}
func (hs *HashSet) Free() {
for i := 0; i < hs.capacity; i++ {
current := hs.buckets[i]
for current != nil {
next := current.next
current = nil
current = next
}
hs.buckets[i] = nil
}
hs.buckets = nil
hs.capacity = 0 hs.size = 0
}
func (hs *HashSet) hashFunction(key string) int {
hash := 0
for _, char := range key {
hash = (hash*31 + int(char)) % hs.capacity
}
return hash
}
func (hs *HashSet) Add(key string) {
if hs.size >= hs.capacity*3/4 {
hs.resize()
}
index := hs.hashFunction(key)
current := hs.buckets[index]
for current != nil {
if current.key == key {
return
}
current = current.next
}
newNode := &SetNode{key: key, next: hs.buckets[index]}
hs.buckets[index] = newNode
hs.size++
}
func (hs *HashSet) Remove(key string) {
index := hs.hashFunction(key)
current := hs.buckets[index]
var prev *SetNode = nil
for current != nil {
if current.key == key {
if prev == nil {
hs.buckets[index] = current.next

} else {
prev.next = current.next
}
hs.size-return
}
prev = current
current = current.next
}
}
func (hs *HashSet) Contains(key string) bool {
index := hs.hashFunction(key)
current := hs.buckets[index]
for current != nil {
if current.key == key {
return true
}
current = current.next
}
return false
}
func (hs *HashSet) Size() int {
return hs.size
}
func (hs *HashSet) resize() {
newCapacity := hs.capacity * 2
newBuckets := make([]*SetNode, newCapacity)
for i := 0; i < hs.capacity; i++ {
current := hs.buckets[i]
for current != nil {
next := current.next
newIndex := hs.hashFunction(current.key)
current.next = newBuckets[newIndex]
newBuckets[newIndex] = current current = next
}
}
hs.buckets = newBuckets
hs.capacity = newCapacity
}
func setUnion(result, set1, set2 *HashSet) {
for i := 0; i < set1.capacity; i++ {
current := set1.buckets[i]
for current != nil {
result.Add(current.key)
current = current.next
}
}
for i := 0; i < set2.capacity; i++ {
current := set2.buckets[i]
for current != nil {
result.Add(current.key)
current = current.next
}
}
}
func setIntersection(result, set1, set2 *HashSet) {
for i := 0; i < set1.capacity; i++ {
current := set1.buckets[i]
for current != nil {
if set2.Contains(current.key) {
result.Add(current.key)
}
current = current.next
}
}
}
func setDifference(result, set1, set2 *HashSet) {
for i := 0; i < set1.capacity; i++ {

current := set1.buckets[i]
for current != nil {
if !set2.Contains(current.key) {
result.Add(current.key)
}
current = current.next
}
}
}
func (hs *HashSet) Print() {
if hs.size == 0 {
fmt.Println(" [пусто]")
return
}
elementCount := 0
for i := 0; i < hs.capacity; i++ {
current := hs.buckets[i]
for current != nil {
fmt.Printf(" [%d] %s\n", elementCount, current.key)
current = current.next
elementCount++
}
}
}
func (db *DBMS) FindSetByName(name string) *HashSet {
for i := 0; i < db.setCount; i++ {
if db.sets[i].name == name {
return &db.sets[i]
}
}
return nil
}
func (db *DBMS) CreateSet(name string) *HashSet {
if db.setCount >= MAX_SETS {
return nil
}

newSet := &db.sets[db.setCount]
newSet.Init(name, 16)
db.setCount++
return newSet
}
func (db *DBMS) executeSetCommand(command string, filename string) {
parts := strings.Fields(command)
if len(parts) < 2 {
fmt.Println("Неверный формат команды")
return
}
cmd := parts[0]
setName := parts[1]
switch cmd {
case "HADD":
if len(parts) < 3 {
fmt.Println("Неверный формат команды HADD")
return
}
value := strings.Join(parts[2:], " ")
set := db.FindSetByName(setName)
if set == nil {
set = db.CreateSet(setName)
}
set.Add(value)
db.SaveToFile(filename)
fmt.Println("Успешно!")
case "HDEL":
if len(parts) < 3 {
fmt.Println("Неверный формат команды HDEL")
return
}
value := strings.Join(parts[2:], " ")
if set := db.FindSetByName(setName); set != nil {
set.Remove(value)
db.SaveToFile(filename)
fmt.Println("Успешно!")

} else {
fmt.Println("Множество не найдено")
}
case "H_AT":
if len(parts) < 3 {
fmt.Println("Неверный формат команды H_AT")
return
}
value := strings.Join(parts[2:], " ")
if set := db.FindSetByName(setName); set != nil {
if set.Contains(value) {
fmt.Printf("Элемент '%s' присутствует в множестве\n", value)
} else {
fmt.Printf("Элемент '%s' отсутствует в множестве\n", value)
}
} else {
fmt.Println("Множество не найдено")
}
case "HSIZE":
if set := db.FindSetByName(setName); set != nil {
fmt.Println(set.Size())
} else {
fmt.Println("Множество не найдено")
}
case "HUNION":
if len(parts) < 4 {
fmt.Println("Неверный формат команды HUNION")
return
}
resultName := parts[1]
setName1 := parts[2]
setName2 := parts[3]
set1 := db.FindSetByName(setName1)
set2 := db.FindSetByName(setName2)
if set1 != nil && set2 != nil {
result := db.FindSetByName(resultName)

if result == nil {
result = db.CreateSet(resultName)
} else {
result.Free()
result.Init(resultName, 16)
}
setUnion(result, set1, set2)
db.SaveToFile(filename)
fmt.Println("Объединение выполнено успешно!")
} else {
fmt.Println("Одно из множеств не найдено")
}
case "HINTER":
if len(parts) < 4 {
fmt.Println("Неверный формат команды HINTER")
return
}
resultName := parts[1]
setName1 := parts[2]
setName2 := parts[3]
set1 := db.FindSetByName(setName1)
set2 := db.FindSetByName(setName2)
if set1 != nil && set2 != nil {
result := db.FindSetByName(resultName)
if result == nil {
result = db.CreateSet(resultName)
} else {
result.Free()
result.Init(resultName, 16)
}
setIntersection(result, set1, set2)
db.SaveToFile(filename)
fmt.Println("Пересечение выполнено успешно!")
} else {
fmt.Println("Одно из множеств не найдено")
}

case "HDIFF":
if len(parts) < 4 {
fmt.Println("Неверный формат команды HDIFF")
return
}
resultName := parts[1]
setName1 := parts[2]
setName2 := parts[3]
set1 := db.FindSetByName(setName1)
set2 := db.FindSetByName(setName2)
if set1 != nil && set2 != nil {
result := db.FindSetByName(resultName)
if result == nil {
result = db.CreateSet(resultName)
} else {
result.Free()
result.Init(resultName, 16)
}
setDifference(result, set1, set2)
db.SaveToFile(filename)
fmt.Println("Разность выполнена успешно!")
} else {
fmt.Println("Одно из множеств не найдено")
}
default:
fmt.Println("Неизвестная команда множества")
}
}

