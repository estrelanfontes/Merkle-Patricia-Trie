// Delete remove uma chave da árvore
func (t *MerklePatriciaTrie) Delete(key []byte) error {
    if t.Root == nil {
        return nil
    }
    
    nibbles := BytesToNibbles(key)
    newRoot, deleted, err := t.delete(t.Root, nibbles)
    if err != nil {
        return err
    }
    
    t.Root = newRoot
    if deleted {
        t.size--
    }
    return nil
}

// delete é a função recursiva de remoção
func (t *MerklePatriciaTrie) delete(node Node, path []Nibble) (Node, bool, error) {
    if node == nil {
        return nil, false, nil
    }
    
    switch n := node.(type) {
    case *LeafNode:
        return t.deleteFromLeaf(n, path)
        
    case *ExtensionNode:
        return t.deleteFromExtension(n, path)
        
    case *BranchNode:
        return t.deleteFromBranch(n, path)
        
    default:
        return nil, false, fmt.Errorf("unknown node type")
    }
}

// deleteFromLeaf remove de um nó folha
func (t *MerklePatriciaTrie) deleteFromLeaf(leaf *LeafNode, path []Nibble) (Node, bool, error) {
    // Verifica se é a folha correta
    encodedLeaf := encodePath(leaf.Path, true)
    encodedPath := encodePath(path, true)
    
    if bytes.Equal(encodedLeaf, encodedPath) {
        return nil, true, nil // Remove a folha
    }
    
    return leaf, false, nil
}

// deleteFromExtension remove de um nó de extensão
func (t *MerklePatriciaTrie) deleteFromExtension(ext *ExtensionNode, path []Nibble) (Node, bool, error) {
    // Verifica prefixo
    if len(path) < len(ext.Path) {
        return ext, false, nil
    }
    
    for i := 0; i < len(ext.Path); i++ {
        if path[i] != ext.Path[i] {
            return ext, false, nil
        }
    }
    
    // Remove do próximo nó
    newNext, deleted, err := t.delete(ext.Next, path[len(ext.Path):])
    if err != nil {
        return nil, false, err
    }
    
    if !deleted {
        return ext, false, nil
    }
    
    // Se próximo nó é nil, remover extensão
    if newNext == nil {
        return nil, true, nil
    }
    
    // Otimização: se próximo nó é folha ou extensão, mesclar
    ext.Next = newNext
    ext.dirty = true
    
    // Tentar mesclar com próximo nó se for extensão
    if nextExt, ok := newNext.(*ExtensionNode); ok {
        // Mesclar caminhos
        mergedPath := append(ext.Path, nextExt.Path...)
        return &ExtensionNode{
            Path:  mergedPath,
            Next:  nextExt.Next,
            dirty: true,
        }, true, nil
    }
    
    // Se próximo nó é folha e extensão tem caminho, pode otimizar
    if _, ok := newNext.(*LeafNode); ok && len(ext.Path) > 0 {
        // Extension node apontando para leaf pode virar leaf
        return &LeafNode{
            Path:  ext.Path,
            Value: t.getLeafValue(newNext),
            dirty: true,
        }, true, nil
    }
    
    return ext, true, nil
}

// deleteFromBranch remove de um nó branch
func (t *MerklePatriciaTrie) deleteFromBranch(branch *BranchNode, path []Nibble) (Node, bool, error) {
    // Caso: caminho vazio - remover valor do branch
    if len(path) == 0 {
        if branch.Value != nil {
            branch.Value = nil
            branch.dirty = true
            
            // Verificar se branch pode ser compactado
            return t.compactBranch(branch), true, nil
        }
        return branch, false, nil
    }
    
    // Remover do filho apropriado
    nextNibble := path[0]
    child := branch.Children[nextNibble]
    
    newChild, deleted, err := t.delete(child, path[1:])
    if err != nil {
        return nil, false, err
    }
    
    if !deleted {
        return branch, false, nil
    }
    
    // Atualizar ou remover filho
    branch.Children[nextNibble] = newChild
    branch.dirty = true
    
    // Verificar se branch pode ser compactado
    return t.compactBranch(branch), true, nil
}

// compactBranch tenta compactar um branch node se possível
func (t *MerklePatriciaTrie) compactBranch(branch *BranchNode) Node {
    // Contar filhos não-nulos
    var children []int
    for i, child := range branch.Children {
        if child != nil {
            children = append(children, i)
        }
    }
    
    // Caso 1: Branch vazio e sem valor
    if len(children) == 0 && branch.Value == nil {
        return nil
    }
    
    // Caso 2: Branch tem valor e 1 filho
    if len(children) == 1 && branch.Value != nil {
        // Mantém como branch (não compacta para manter valor)
        return branch
    }
    
    // Caso 3: Branch tem apenas 1 filho e sem valor
    if len(children) == 1 && branch.Value == nil {
        childIdx := children[0]
        child := branch.Children[childIdx]
        
        // Criar path com o nibble do filho
        path := []Nibble{Nibble(childIdx)}
        
        // Se filho é folha, combinar caminhos
        if leaf, ok := child.(*LeafNode); ok {
            return &LeafNode{
                Path:  append(path, leaf.Path...),
                Value: leaf.Value,
                dirty: true,
            }
        }
        
        // Se filho é extensão, combinar caminhos
        if ext, ok := child.(*ExtensionNode); ok {
            return &ExtensionNode{
                Path: append(path, ext.Path...),
                Next: ext.Next,
                dirty: true,
            }
        }
        
        // Se filho é branch, criar extensão
        return &ExtensionNode{
            Path:  path,
            Next:  child,
            dirty: true,
        }
    }
    
    return branch
}

// getLeafValue extrai valor de um nó folha (auxiliar)
func (t *MerklePatriciaTrie) getLeafValue(node Node) []byte {
    if leaf, ok := node.(*LeafNode); ok {
        return leaf.Value
    }
    return nil
}