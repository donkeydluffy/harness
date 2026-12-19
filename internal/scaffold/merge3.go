package scaffold

import (
	"fmt"
	"strings"
)

// MergeResult 描述离线逐行三方合并的结果（IF-094，AC-090-2）。
type MergeResult struct {
	Content       []byte   // 无行级重叠冲突时的合并结果；存在冲突时为 nil
	Conflicted    bool     // 是否存在行级重叠冲突
	ConflictLines []string // 冲突行区段摘要（基于当前磁盘行号，如 "L1-L3"）
	Summary       string   // 人类可读合并摘要
}

type lineHunk struct {
	b0, b1 int
	s0, s1 int
}

// Merge3 对基线原文 base、当前磁盘版本 ours 与新版模板 theirs 执行纯 Go 离线逐行三方合并（IF-094，AC-090-2）。
// 无行级重叠冲突时返回 Conflicted=false 与合并后字节；存在重叠冲突时返回 Conflicted=true、Content=nil 与冲突行区段，
// 绝不向用户原文件写入破坏性冲突标记。
//
// harness:IF-094
func Merge3(base, ours, theirs []byte) MergeResult {
	bLines, bTrail := splitNormLines(base)
	oLines, oTrail := splitNormLines(ours)
	tLines, tTrail := splitNormLines(theirs)
	trailNL := oTrail || tTrail || bTrail

	if equalLines(oLines, tLines) {
		return MergeResult{Content: joinLines(oLines, oTrail || tTrail), Summary: "双方内容已一致"}
	}
	if equalLines(bLines, oLines) {
		return MergeResult{Content: joinLines(tLines, tTrail), Summary: fmt.Sprintf("三方合并成功：应用上游变更（+%d/-%d）", len(tLines), len(bLines))}
	}
	if equalLines(bLines, tLines) {
		return MergeResult{Content: joinLines(oLines, oTrail), Summary: "三方合并成功：保留本地修改"}
	}

	hO := diffHunks(bLines, oLines)
	hT := diffHunks(bLines, tLines)

	var (
		out              []string
		conflicts        []string
		bPos, oPos, tPos int
		iO, iT           int
		locAdd, locDel   int
		upAdd, upDel     int
	)
	for iO < len(hO) || iT < len(hT) {
		var spanB0, spanB1 int
		hasO, hasT := false, false
		if iT >= len(hT) || (iO < len(hO) && hO[iO].b0 <= hT[iT].b0) {
			spanB0, spanB1 = hO[iO].b0, hO[iO].b1
			hasO = true
			iO++
		} else {
			spanB0, spanB1 = hT[iT].b0, hT[iT].b1
			hasT = true
			iT++
		}
		// 合并所有与 [spanB0, spanB1) 重叠或在同一插入点相接的变更块
		for {
			extended := false
			for iO < len(hO) && hunksOverlap(spanB0, spanB1, hO[iO].b0, hO[iO].b1) {
				if hO[iO].b1 > spanB1 {
					spanB1 = hO[iO].b1
				}
				hasO = true
				iO++
				extended = true
			}
			for iT < len(hT) && hunksOverlap(spanB0, spanB1, hT[iT].b0, hT[iT].b1) {
				if hT[iT].b1 > spanB1 {
					spanB1 = hT[iT].b1
				}
				hasT = true
				iT++
				extended = true
			}
			if !extended {
				break
			}
		}

		if spanB0 > bPos {
			unchanged := spanB0 - bPos
			out = append(out, bLines[bPos:spanB0]...)
			bPos += unchanged
			oPos += unchanged
			tPos += unchanged
		}
		// 算出 ours 与 theirs 在 [spanB0, spanB1) 上对应的行切片边界
		nextO := mapBaseToSide(bPos, spanB1, oPos, hO[:iO])
		nextT := mapBaseToSide(bPos, spanB1, tPos, hT[:iT])
		oSeg := oLines[oPos:nextO]
		tSeg := tLines[tPos:nextT]

		switch {
		case hasO && !hasT:
			out = append(out, oSeg...)
			locAdd += len(oSeg)
			locDel += spanB1 - spanB0
		case !hasO && hasT:
			out = append(out, tSeg...)
			upAdd += len(tSeg)
			upDel += spanB1 - spanB0
		case equalLines(oSeg, tSeg):
			out = append(out, tSeg...)
		default:
			conflicts = append(conflicts, formatLineRange(oPos, nextO))
		}
		bPos, oPos, tPos = spanB1, nextO, nextT
	}
	if bPos < len(bLines) {
		out = append(out, bLines[bPos:]...)
	}

	if len(conflicts) > 0 {
		return MergeResult{
			Conflicted:    true,
			ConflictLines: conflicts,
			Summary:       fmt.Sprintf("三方合并存在 %d 处行级冲突（%s），已保留原文件并生成旁路参考文件", len(conflicts), strings.Join(conflicts, ", ")),
		}
	}
	return MergeResult{
		Content: joinLines(out, trailNL),
		Summary: fmt.Sprintf("三方合并成功：保留双方非重叠修改（本地 +%d/-%d，上游 +%d/-%d）", locAdd, locDel, upAdd, upDel),
	}
}

func splitNormLines(b []byte) ([]string, bool) {
	if len(b) == 0 {
		return nil, false
	}
	s := strings.ReplaceAll(strings.ReplaceAll(string(b), "\r\n", "\n"), "\r", "\n")
	trail := strings.HasSuffix(s, "\n")
	if trail {
		s = s[:len(s)-1]
		if s == "" {
			return []string{""}, true
		}
	}
	return strings.Split(s, "\n"), trail
}

func joinLines(lines []string, trailNL bool) []byte {
	if len(lines) == 0 {
		return nil
	}
	s := strings.Join(lines, "\n")
	if trailNL {
		s += "\n"
	}
	return []byte(s)
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func hunksOverlap(a0, a1, b0, b1 int) bool {
	if a0 == a1 && b0 == b1 {
		return a0 == b0
	}
	if a0 == a1 {
		return b0 <= a0 && a0 <= b1
	}
	if b0 == b1 {
		return a0 <= b0 && b0 <= a1
	}
	return a0 < b1 && b0 < a1
}

// mapBaseToSide 根据消费到当前 span 结束时的所有 hunk，计算 base 索引 spanB1 在该侧切片中的精确位置。
func mapBaseToSide(spanB0, spanB1, sideStart int, consumed []lineHunk) int {
	pos := sideStart
	curB := spanB0
	for _, h := range consumed {
		if h.b1 < spanB0 || (h.b1 == spanB0 && h.b0 < spanB0) {
			continue
		}
		if h.b0 > curB {
			pos += h.b0 - curB
		}
		pos = h.s1
		curB = h.b1
	}
	if spanB1 > curB {
		pos += spanB1 - curB
	}
	return pos
}

func formatLineRange(startIdx, endIdx int) string {
	start := startIdx + 1
	if endIdx <= startIdx {
		return fmt.Sprintf("L%d", start)
	}
	if endIdx == start {
		return fmt.Sprintf("L%d", start)
	}
	return fmt.Sprintf("L%d-L%d", start, endIdx)
}

func diffHunks(base, side []string) []lineHunk {
	// 先裁剪首尾公共行，降低大文件 LCS 矩阵维度
	pre := 0
	for pre < len(base) && pre < len(side) && base[pre] == side[pre] {
		pre++
	}
	suf := 0
	for suf < len(base)-pre && suf < len(side)-pre && base[len(base)-1-suf] == side[len(side)-1-suf] {
		suf++
	}
	bMid := base[pre : len(base)-suf]
	sMid := side[pre : len(side)-suf]
	if len(bMid) == 0 && len(sMid) == 0 {
		return nil
	}
	if len(bMid)*len(sMid) > 250000 {
		return []lineHunk{{b0: pre, b1: len(base) - suf, s0: pre, s1: len(side) - suf}}
	}
	n, m := len(bMid), len(sMid)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if bMid[i] == sMid[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var matches [][2]int
	i, j := 0, 0
	for i < n && j < m {
		if bMid[i] == sMid[j] {
			matches = append(matches, [2]int{pre + i, pre + j})
			i, j = i+1, j+1
		} else if lcs[i+1][j] >= lcs[i][j+1] {
			i++
		} else {
			j++
		}
	}
	matches = append(matches, [2]int{len(base) - suf, len(side) - suf})

	var hunks []lineHunk
	prevB, prevS := pre, pre
	for _, pair := range matches {
		if pair[0] > prevB || pair[1] > prevS {
			hunks = append(hunks, lineHunk{b0: prevB, b1: pair[0], s0: prevS, s1: pair[1]})
		}
		prevB, prevS = pair[0]+1, pair[1]+1
	}
	return hunks
}
