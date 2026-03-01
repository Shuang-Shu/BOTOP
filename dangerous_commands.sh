#!/usr/bin/env bash

# 手动确认后执行：清理已合并的历史报告删除功能 worktree 与功能分支
git worktree remove /home/shuangshu/study/code/demos/ts-demo/wt-2026-03-01-history-list-delete-button
git branch -d feat/2026-03-01-history-list-delete-button
