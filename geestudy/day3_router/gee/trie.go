package gee

import "strings"

type node struct {
	Pattern  string  //待匹配路由  /p/：lang
	Part     string  //路由中的一小部分
	children []*node //子节点
	isWild   bool    //是否精确匹配
}

// 第一个匹配成功的节点  用于插入
func (n *node) matchChild(part string) *node {
	for _, child := range n.children {
		if child.Part == part || child.isWild { //匹配到了 或者到达分支末尾
			return child
		}
	}
	return nil
}

// 所有匹配成功的节点  用于查找
func (n *node) matchChildren(part string) []*node {
	nodes := make([]*node, 0)
	for _, child := range n.children {
		if child.Part == part || child.isWild {
			nodes = append(nodes, child)
		}
	}
	return nodes
}

func (n *node) insert(pattern string, parts []string, height int) {
	if len(parts) == height {
		n.Pattern = pattern
		return
	}

	part := parts[height]
	child := n.matchChild(part)
	if child == nil {
		child = &node{Part: part, isWild: part[0] == ':' || part[0] == '*'}
		n.children = append(n.children, child) // 必须添加到children列表
	}
	child.insert(pattern, parts, height+1) // 无论是否是新节点都要递归插入
}

func (n *node) search(parts []string, height int) *node {
	if len(parts) == height || strings.HasPrefix(n.Part, "*") {
		if n.Pattern == "" {
			return nil
		}
		return n
	}

	part := parts[height]
	children := n.matchChildren(part)

	for _, child := range children {
		result := child.search(parts, height+1)
		if result != nil {
			return result
		}
	}
	return nil
}
