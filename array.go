package main
import (
"fmt"
"strconv"
"strings"
)
type TreeNode struct {

data int
left *TreeNode
right *TreeNode
}
type Tree struct {
root *TreeNode
size int
name string
}
func (t *Tree) Init(name string) {
t.root = nil
t.size = 0
t.name = name
}
func freeTreeNode(node *TreeNode) {
if node == nil {
return
}
freeTreeNode(node.left)
freeTreeNode(node.right)
}
func (t *Tree) Free() {
freeTreeNode(t.root)
t.root = nil
t.size = 0
}
func (t *Tree) Insert(value int) {
newNode := &TreeNode{data: value, left: nil, right: nil}
if t.root == nil {
t.root = newNode
t.size++
return
}
current := t.root for current != nil {
if value < current.data {
if current.left == nil {
current.left = newNode
t.size++
return
}
current = current.left
} else if value > current.data {
if current.right == nil {
current.right = newNode
t.size++
return
}
current = current.right
} else {
return
}
}
}
func (t *Tree) Find(value int) bool {
current := t.root
for current != nil {
if value == current.data {
return true
} else if value < current.data {
current = current.left
} else {
current = current.right
}
}
return false
}
func isTreeFull(node *TreeNode) bool {
if node == nil {
return true
}

if node.left == nil && node.right == nil {
return true
}
if node.left != nil && node.right != nil {
return isTreeFull(node.left) && isTreeFull(node.right)
}
return false
}
func treeHeight(node *TreeNode) int {
if node == nil {
return 0
}
leftHeight := treeHeight(node.left)
rightHeight := treeHeight(node.right)
if leftHeight > rightHeight {
return leftHeight + 1
}
return rightHeight + 1
}
func printPreOrder(node *TreeNode) {
if node == nil {
return
}
fmt.Printf("%d ", node.data)
printPreOrder(node.left)
printPreOrder(node.right)
}
func printInOrder(node *TreeNode) {
if node == nil {
return
}
printInOrder(node.left)
fmt.Printf("%d ", node.data)
printInOrder(node.right)

}
func printPostOrder(node *TreeNode) {
if node == nil {
return
}
printPostOrder(node.left)
printPostOrder(node.right)
fmt.Printf("%d ", node.data)
}
func printLevelOrder(node *TreeNode) {
if node == nil {
return
}
queue := []*TreeNode{node}
for len(queue) > 0 {
levelSize := len(queue)
for i := 0; i < levelSize; i++ {
current := queue[0]
queue = queue[1:]
fmt.Printf("%d ", current.data)
if current.left != nil {
queue = append(queue, current.left)
}
if current.right != nil {
queue = append(queue, current.right)
}
}
}
}
func collectLeavesInOrder(node *TreeNode, leaves *[]int) {
if node == nil {
return
}
collectLeavesInOrder(node.left, leaves)

if node.left == nil && node.right == nil {
*leaves = append(*leaves, node.data)
}
collectLeavesInOrder(node.right, leaves)
}
func (t *Tree) PrintLeaves() {
if t.root == nil {
fmt.Println("Дерево пусто")
return
}
var leaves []int
collectLeavesInOrder(t.root, &leaves)
if len(leaves) == 0 {
fmt.Println("В дереве нет листьев")
} else {
fmt.Print("Листья дерева в порядке возрастания: ")
for i, leaf := range leaves {
fmt.Print(leaf)
if i < len(leaves)-1 {
fmt.Print(" ")
}
}
fmt.Println()
}
}
func (db *DBMS) FindTreeByName(name string) *Tree {
for i := 0; i < db.treeCount; i++ {
if db.trees[i].name == name {
return &db.trees[i]
}
}
return nil
}
func (db *DBMS) CreateTree(name string) *Tree {

if db.treeCount >= MAX_TREES {
return nil
}
newTree := &db.trees[db.treeCount]
newTree.Init(name)
db.treeCount++
return newTree
}
func (db *DBMS) executeTreeCommand(command string, filename string) {
parts := strings.Fields(command)
if len(parts) < 2 {
fmt.Println("Неверный формат команды")
return
}
cmd := parts[0]
treeName := parts[1]
switch cmd {
case "TINSERT":
if len(parts) < 3 {
fmt.Println("Неверный формат команды TINSERT")
return
}
value, err := strconv.Atoi(parts[2])
if err != nil {
fmt.Println("Неверный формат числа")
return
}
tree := db.FindTreeByName(treeName)
if tree == nil {
tree = db.CreateTree(treeName)
}
tree.Insert(value)
db.SaveToFile(filename)
fmt.Println("Успешно!")
case "TFIND":
if len(parts) < 3 {

fmt.Println("Неверный формат команды TFIND")
return
}
value, err := strconv.Atoi(parts[2])
if err != nil {
fmt.Println("Неверный формат числа")
return
}
if tree := db.FindTreeByName(treeName); tree != nil {
if tree.Find(value) {
fmt.Printf("Найдено: %d\n", value)
} else {
fmt.Printf("Значение %d не найдено\n", value)
}
} else {
fmt.Println("Дерево не найдено")
}
case "TFULL":
if tree := db.FindTreeByName(treeName); tree != nil {
if isTreeFull(tree.root) {
fmt.Println("Дерево является полным")
} else {
fmt.Println("Дерево не является полным")
}
} else {
fmt.Println("Дерево не найдено")
}
case "TDELETE":
if tree := db.FindTreeByName(treeName); tree != nil {
tree.Free()
db.SaveToFile(filename)
fmt.Println("Успешно!")
} else {
fmt.Println("Дерево не найдено")
}
case "TSIZE":
if tree := db.FindTreeByName(treeName); tree != nil {
fmt.Println(tree.size)

} else {
fmt.Println("Дерево не найдено")
}
case "THEIGHT":
if tree := db.FindTreeByName(treeName); tree != nil {
height := treeHeight(tree.root)
fmt.Println(height)
} else {
fmt.Println("Дерево не найдено")
}
case "TLEAVES":
if tree := db.FindTreeByName(treeName); tree != nil {
tree.PrintLeaves()
} else {
fmt.Println("Дерево не найдено")
}
case "TSEQUENCE":
if len(parts) < 3 {
fmt.Println("Неверный формат команды TSEQUENCE")
return
}
sequence := strings.Join(parts[2:], " ")
tree := db.FindTreeByName(treeName)
if tree == nil {
tree = db.CreateTree(treeName)
}
tree.Free()
tree.Init(treeName)
numStrs := strings.Fields(sequence)
for _, numStr := range numStrs {
num, err := strconv.Atoi(numStr)
if err == nil {
tree.Insert(num)
}
}

height := treeHeight(tree.root)
fmt.Println(height)
db.SaveToFile(filename)
default:
fmt.Println("Неизвестная команда дерева")
}
}

