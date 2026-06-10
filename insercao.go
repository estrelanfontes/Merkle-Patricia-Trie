// Insert insere um par chave-valor na árvore
func (t *MerklePatriciaTrie) Insert(key []byte, value []byte) error {
    if len(value) == 0 {
        return t.Delete(key)
    }
    
    nibbles := BytesToNibbles(key)
    newRoot, inserted, err := t.insert(t.Root, nibbles, value)
    if err != nil {
        return err
    }
    
    t.Root = newRoot
    if inserted {
        t.size++
    }
    return nil
}

// insert é a função recursiva principal
func (t *MerklePatriciaTrie) insert(node Node, path []Nibble, value []byte) (Node, bool, error) {
    // Caso 1: Nó vazio - criar folha
    if node == nil {
        leaf := &LeafNode{
            Path:  path,
            Value: value,
        }
        leaf.dirty = true
        return leaf, true, nil
    }
    
    switch n := node.(type) {
    case *LeafNode:
        return t.insertIntoLeaf(n, path, value)
        
    case *ExtensionNode:
        return t.insertIntoExtension(n, path, value)
        
    case *BranchNode:
        return t.insertIntoBranch(n, path, value)
        
    default:
        return nil, false, fmt.Errorf("unknown node type")
    }
}

// insertIntoLeaf insere em um nó folha
func (t *MerklePatriciaTrie) insertIntoLeaf(leaf *LeafNode, path []Nibble, value []byte) (Node, bool, error) {
    commonLen := commonPrefixLength(leaf.Path, path)
    
    // Caso: caminhos idênticos - atualizar valor
    if commonLen == len(leaf.Path) && commonLen == len(path) {
        leaf.Value = value
        leaf.dirty = true
        return leaf, false, nil // false = não inseriu novo, só atualizou
    }
    
    // Criar nó branch no ponto de divergência
    branch := &BranchNode{dirty: true}
    
    // Processar caminho antigo
    if commonLen < len(leaf.Path) {
        remainingPath := leaf.Path[commonLen+1:]
        nextNibble := leaf.Path[commonLen]
        
        newLeaf := &LeafNode{
            Path:  remainingPath,
            Value: leaf.Value,
        }
        newLeaf.dirty = true
        branch.Children[nextNibble] = newLeaf
    } else {
        branch.Value = leaf.Value
    }
    
    // Processar novo caminho
    if commonLen < len(path) {
        remainingPath := path[commonLen+1:]
        nextNibble := path[commonLen]
        
        newLeaf := &LeafNode{
            Path:  remainingPath,
            Value: value,
        }
        newLeaf.dirty = true
        
        if branch.Children[nextNibble] != nil {
            // Merge necessário (raro)
            merged, _, err := t.insert(branch.Children[nextNibble], remainingPath, value)
            if err != nil {
                return nil, false, err
            }
            branch.Children[nextNibble] = merged
        } else {
            branch.Children[nextNibble] = newLeaf
        }
    } else {
        branch.Value = value
    }
    
    // Se há prefixo comum, encapsular em extension node
    if commonLen > 0 {
        ext := &ExtensionNode{
            Path:  path[:commonLen],
            Next:  branch,
            dirty: true,
        }
        return ext, true, nil
    }
    
    return branch, true, nil
}

// insertIntoExtension insere em um nó de extensão
func (t *MerklePatriciaTrie) insertIntoExtension(ext *ExtensionNode, path []Nibble, value []byte) (Node, bool, error) {
    commonLen := commonPrefixLength(ext.Path, path)
    
    // Caso: caminhos batem completamente - continuar recursão
    if commonLen == len(ext.Path) {
        remainingPath := path[commonLen:]
        newNext, inserted, err := t.insert(ext.Next, remainingPath, value)
        if err != nil {
            return nil, false, err
        }
        ext.Next = newNext
        ext.dirty = true
        return ext, inserted, nil
    }
    
    // Precisa quebrar o nó de extensão
    branch := &BranchNode{dirty: true}
    
    // Processar o resto do caminho da extensão antiga
    if commonLen < len(ext.Path) {
        remainingPath := ext.Path[commonLen+1:]
        nextNibble := ext.Path[commonLen]
        
        if len(remainingPath) == 0 {
            branch.Children[nextNibble] = ext.Next
        } else {
            branch.Children[nextNibble] = &ExtensionNode{
                Path:  remainingPath,
                Next:  ext.Next,
                dirty: true,
            }
        }
    }
    
    // Processar novo caminho
    if commonLen < len(path) {
        remainingPath := path[commonLen+1:]
        nextNibble := path[commonLen]
        
        newLeaf := &LeafNode{
            Path:  remainingPath,
            Value: value,
        }
        newLeaf.dirty = true
        
        if branch.Children[nextNibble] != nil {
            merged, _, err := t.insert(branch.Children[nextNibble], remainingPath, value)
            if err != nil {
                return nil, false, err
            }
            branch.Children[nextNibble] = merged
        } else {
            branch.Children[nextNibble] = newLeaf
        }
    } else {
        branch.Value = value
    }
    
    // Criar nova extensão se necessário
    if commonLen > 0 {
        return &ExtensionNode{
            Path:  path[:commonLen],
            Next:  branch,
            dirty: true,
        }, true, nil
    }
    
    return branch, true, nil
}

// insertIntoBranch insere em um nó branch
func (t *MerklePatriciaTrie) insertIntoBranch(branch *BranchNode, path []Nibble, value []byte) (Node, bool, error) {
    // Caso: caminho vazio - armazenar valor neste nó
    if len(path) == 0 {
        if branch.Value == nil {
            branch.Value = value
            branch.dirty = true
            return branch, true, nil
        }
        branch.Value = value
        branch.dirty = true
        return branch, false, nil
    }
    
    // Continuar no filho apropriado
    nextNibble := path[0]
    remainingPath := path[1:]
    
    child := branch.Children[nextNibble]
    newChild, inserted, err := t.insert(child, remainingPath, value)
    if err != nil {
        return nil, false, err
    }
    
    branch.Children[nextNibble] = newChild
    branch.dirty = true
    
    return branch, inserted, nil
}