// Size retorna o número de elementos na árvore
func (t *MerklePatriciaTrie) Size() int {
    return t.size
}

// RootHash retorna o hash da raiz (Merkle root)
func (t *MerklePatriciaTrie) RootHash() []byte {
    if t.Root == nil {
        // Hash de árvore vazia
        hasher := sha256.New()
        return hasher.Sum(nil)
    }
    
    if t.Root.isDirty() {
        hash := hashNode(t.Root)
        t.Root.setHash(hash)
    }
    
    return t.Root.Hash()
}

// UpdateHash atualiza os hashes de toda a árvore
func (t *MerklePatriciaTrie) UpdateHash() {
    if t.Root != nil {
        t.updateNodeHash(t.Root)
    }
}

func (t *MerklePatriciaTrie) updateNodeHash(node Node) []byte {
    if node == nil {
        return nil
    }
    
    var hash []byte
    
    switch n := node.(type) {
    case *LeafNode:
        hash = hashNode(n)
        
    case *ExtensionNode:
        t.updateNodeHash(n.Next)
        hash = hashNode(n)
        
    case *BranchNode:
        for i, child := range n.Children {
            if child != nil {
                t.updateNodeHash(child)
            }
        }
        hash = hashNode(n)
    }
    
    n.setHash(hash)
    return hash
}

// String representations for debugging
func (l *LeafNode) String() string {
    return fmt.Sprintf("Leaf{path:%v, value:%x, hash:%x}", 
        l.Path, l.Value, l.hash[:8])
}

func (e *ExtensionNode) String() string {
    return fmt.Sprintf("Ext{path:%v, next:%v, hash:%x}", 
        e.Path, e.Next, e.hash[:8])
}

func (b *BranchNode) String() string {
    children := 0
    for i, child := range b.Children {
        if child != nil {
            children++
            _ = i
        }
    }
    return fmt.Sprintf("Branch{children:%d, value:%v, hash:%x}", 
        children, b.Value != nil, b.hash[:8])
}

func (t *MerklePatriciaTrie) String() string {
    return fmt.Sprintf("MPT{size:%d, root:%v}", t.size, t.Root)
}

// PrintTree imprime a árvore de forma legível
func (t *MerklePatriciaTrie) PrintTree() {
    fmt.Println("=== Merkle Patricia Trie ===")
    fmt.Printf("Size: %d, Root Hash: %x\n", t.size, t.RootHash())
    if t.Root != nil {
        t.printNode(t.Root, 0)
    }
}

func (t *MerklePatriciaTrie) printNode(node Node, depth int) {
    indent := strings.Repeat("  ", depth)
    
    if node == nil {
        fmt.Printf("%s[nil]\n", indent)
        return
    }
    
    switch n := node.(type) {
    case *LeafNode:
        key := NibblesToBytes(n.Path)
        fmt.Printf("%s📄 Leaf: key=%x (%v), value=%x\n", 
            indent, key, n.Path, n.Value)
        
    case *ExtensionNode:
        fmt.Printf("%s🔗 Extension: path=%v\n", indent, n.Path)
        t.printNode(n.Next, depth+1)
        
    case *BranchNode:
        fmt.Printf("%s🌿 Branch: value=%v\n", indent, n.Value != nil)
        for i, child := range n.Children {
            if child != nil {
                fmt.Printf("%s  [%x]:\n", indent, i)
                t.printNode(child, depth+2)
            }
        }
    }
}