package helper

import (
	"my-wallet/services/accounting-service/internal/dto"
	"my-wallet/services/accounting-service/internal/model"
)

func BuildCOATreeRecursive(accounts []model.Account) []*dto.AccountNode {
	childrenMap := make(map[uint][]model.Account)
	var roots []model.Account

	for _, acc := range accounts {
		if acc.ParentID != nil {
			childrenMap[*acc.ParentID] = append(childrenMap[*acc.ParentID], acc)
		} else {
			roots = append(roots, acc)
		}
	}

	var buildTree func(acc model.Account) *dto.AccountNode
	buildTree = func(acc model.Account) *dto.AccountNode {
		node := &dto.AccountNode{
			ID:         acc.ID,
			Name:       acc.Name,
			Code:       acc.Code,
			Type:       string(acc.Type),
			IsLeafNode: acc.IsLeafNode,
		}

		for _, child := range childrenMap[acc.ID] {
			node.Children = append(node.Children, *buildTree(child))
		}

		return node
	}

	var tree []*dto.AccountNode
	for _, root := range roots {
		tree = append(tree, buildTree(root))
	}

	return tree
}
