package main
import (
"fmt"

"strconv"
"strings"
)
type DynamicArray struct {
data []string

capacity int
size int

}
func (da *DynamicArray) Init(initialCapacity int) {
da.data = make([]string, 0, initialCapacity)
da.capacity = initialCapacity
da.size = 0
}
func (da *DynamicArray) Free() {
da.data = nil
da.capacity = 0
da.size = 0
}
func (da *DynamicArray) PushBack(value string) {
if da.size >= da.capacity {
da.resize()
}
da.data = append(da.data, value)
da.size++
}
func (da *DynamicArray) InsertAt(index int, value string) {
if index < 0 || index > da.size {
return
}
if da.size >= da.capacity {
da.resize()
}
da.data = append(da.data[:index], append([]string{value}, da.data[index:]...)...)
da.size++

}
func (da *DynamicArray) GetAt(index int) string {
if index < 0 || index >= da.size {
return ""
}
return da.data[index]
}
func (da *DynamicArray) RemoveAt(index int) {
if index < 0 || index >= da.size {
return
}
da.data = append(da.data[:index], da.data[index+1:]...)
da.size-}
func (da *DynamicArray) ReplaceAt(index int, value string) {
if index < 0 || index >= da.size {
return
}
da.data[index] = value
}
func (da *DynamicArray) Size() int {
return da.size
}
func (da *DynamicArray) resize() {
da.capacity *= 2
newData := make([]string, da.size, da.capacity)
copy(newData, da.data)
da.data = newData
}
func (da *DynamicArray) Print() {
if da.size == 0 {
fmt.Println(" [пусто]")
return
}

for i := 0; i < da.size; i++ {
fmt.Printf(" [%d] %s\n", i, da.data[i])
}
}
func (db *DBMS) FindArrayByName(name string) *DynamicArray {
for i := 0; i < db.arrayCount; i++ {
if db.arrays[i].size > 0 && db.arrays[i].data[0] == name {
return &db.arrays[i]
}
}
return nil
}
func (db *DBMS) CreateArray(name string) *DynamicArray {
if db.arrayCount >= MAX_ARRAYS {
return nil
}
newArray := &db.arrays[db.arrayCount]
newArray.Init(10)
newArray.PushBack(name)
db.arrayCount++
return newArray
}
func (db *DBMS) executeArrayCommand(command string, filename string) {
parts := strings.Fields(command)
if len(parts) < 2 {
fmt.Println("Неверный формат команды")
return
}
cmd := parts[0]
arrayName := parts[1]
switch cmd {
case "MPUSH":
if len(parts) < 3 {
fmt.Println("Неверный формат команды MPUSH")

return
}
value := strings.Join(parts[2:], " ")
array := db.FindArrayByName(arrayName)
if array == nil {
array = db.CreateArray(arrayName)
}
array.PushBack(value)
db.SaveToFile(filename)
fmt.Println("Успешно!")
case "MINSERT":
if len(parts) < 4 {
fmt.Println("Неверный формат команды MINSERT")
return
}
index, err := strconv.Atoi(parts[2])
if err != nil {
fmt.Println("Неверный индекс")
return
}
value := strings.Join(parts[3:], " ")
if array := db.FindArrayByName(arrayName); array != nil {
array.InsertAt(index+1, value)
db.SaveToFile(filename)
fmt.Println("Успешно!")
} else {
fmt.Println("Массив не найден")
}
case "MGET":
if len(parts) < 3 {
fmt.Println("Неверный формат команды MGET")
return
}
index, err := strconv.Atoi(parts[2])
if err != nil {
fmt.Println("Неверный индекс")
return
}
if array := db.FindArrayByName(arrayName); array != nil {

value := array.GetAt(index + 1)
if value != "" {
fmt.Println(value)
} else {
fmt.Println("Несуществующий индекс")
}
} else {
fmt.Println("Массив не найден")
}
case "MDEL":
if len(parts) < 3 {
fmt.Println("Неверный формат команды MDEL")
return
}
index, err := strconv.Atoi(parts[2])
if err != nil {
fmt.Println("Неверный индекс")
return
}
if array := db.FindArrayByName(arrayName); array != nil {
array.RemoveAt(index + 1)
db.SaveToFile(filename)
fmt.Println("Успешно!")
} else {
fmt.Println("Массив не найден")
}
case "MREPLACE":
if len(parts) < 4 {
fmt.Println("Неверный формат команды MREPLACE")
return
}
index, err := strconv.Atoi(parts[2])
if err != nil {
fmt.Println("Неверный индекс")
return
}
value := strings.Join(parts[3:], " ")
if array := db.FindArrayByName(arrayName); array != nil {
array.ReplaceAt(index+1, value)

db.SaveToFile(filename)
fmt.Println("Успешно!")
} else {
fmt.Println("Массив не найден")
}
case "MSIZE":
if array := db.FindArrayByName(arrayName); array != nil {
fmt.Println(array.Size() - 1)
} else {
fmt.Println("Массив не найден")
}
case "MSUBS":
db.executeMSubsCommand(arrayName)
default:
fmt.Println("Неизвестная команда массива")
}
}
func (db *DBMS) executeMSubsCommand(arrayName string) {
array := db.FindArrayByName(arrayName)
if array == nil {
fmt.Printf("Массив '%s' не найден\n", arrayName)
return
}
elementCount := array.Size() - 1
if elementCount == 0 {
fmt.Printf("Массив '%s' пуст\n", arrayName)
fmt.Println("Единственный подмассив: {}")
return
}
elements := make([]string, elementCount)
for i := 0; i < elementCount; i++ {
elements[i] = array.GetAt(i + 1)
}
total := 1 << elementCount subarrayCount := 0
fmt.Printf("Все подмассивы массива (%d всего):\n", total)
fmt.Println("==================================")
for mask := 0; mask < total; mask++ {
var currentSubarray []string
for i := 0; i < elementCount; i++ {
if mask&(1<<i) != 0 {
currentSubarray = append(currentSubarray, elements[i])
}
}
fmt.Print("{")
for i, val := range currentSubarray {
fmt.Print(val)
if i < len(currentSubarray)-1 {
fmt.Print(", ")
}
}
fmt.Println("}")
subarrayCount++
}
fmt.Println("==================================")
fmt.Printf("Всего выведено подмассивов: %d\n", subarrayCount)
}

