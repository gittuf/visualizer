import test from "node:test"
import assert from "node:assert/strict"

import { fetchCommits, fetchMetadata, queryPolicy } from "../lib/api.ts"
import { buildComparisonResult } from "../screens/visualizer/compare.utils.ts"

test("fetchCommits handles plain-text HTTP error responses without body-already-read failure", async () => {
  const originalFetch = globalThis.fetch
  globalThis.fetch = async () =>
    new Response("bad gateway from proxy", {
      status: 502,
      headers: { "Content-Type": "text/plain" },
    })

  try {
    await assert.rejects(
      fetchCommits("https://github.com/gittuf/gittuf"),
      (err) => err instanceof Error && err.message === "bad gateway from proxy",
    )
  } finally {
    globalThis.fetch = originalFetch
  }
})

test("fetchMetadata formats structured API error and details", async () => {
  const originalFetch = globalThis.fetch
  globalThis.fetch = async () =>
    new Response(JSON.stringify({ error: "Not found", details: "commit missing" }), {
      status: 404,
      headers: { "Content-Type": "application/json" },
    })

  try {
    await assert.rejects(
      fetchMetadata("/tmp/repo", "abc1234", "root.json"),
      (err) => err instanceof Error && err.message === "Not found: commit missing",
    )
  } finally {
    globalThis.fetch = originalFetch
  }
})

test("queryPolicy trims whitespace before selecting remote vs local endpoint", async () => {
  const originalFetch = globalThis.fetch
  const calls = []
  globalThis.fetch = async (url, init) => {
    calls.push({ url: String(url), body: JSON.parse(String(init?.body ?? "{}")) })
    return new Response(
      JSON.stringify({
        branch: "main",
        path: "README.md",
        principals: [],
        threshold: 1,
      }),
      { status: 200, headers: { "Content-Type": "application/json" } },
    )
  }

  try {
    await queryPolicy("  https://github.com/gittuf/gittuf  ", "deadbeef", "main", "README.md")
    assert.equal(calls.length, 1)
    assert.ok(calls[0].url.endsWith("/policy-query"))
    assert.equal(calls[0].body.url, "https://github.com/gittuf/gittuf")
  } finally {
    globalThis.fetch = originalFetch
  }
})

test("buildComparisonResult summarizes added, removed, and modified policy lanes", () => {
  const base = {
    repositoryLabel: "gittuf/gittuf",
    branchLabel: "Branch: main",
    lanes: [
      {
        key: "protect-main",
        branchName: "main",
        pathLabel: "refs/heads/main",
        roleLabel: "protect-main",
        approvals: "1 approval",
        principals: [{ name: "alice" }, { name: "bob" }],
      },
    ],
  }
  const compare = {
    repositoryLabel: "gittuf/gittuf",
    branchLabel: "Branch: main",
    lanes: [
      {
        key: "protect-main",
        branchName: "main",
        pathLabel: "refs/heads/main",
        roleLabel: "protect-main",
        approvals: "2 approvals",
        principals: [{ name: "alice" }, { name: "carol" }],
      },
      {
        key: "release-tags",
        branchName: "tags",
        pathLabel: "refs/tags/*",
        roleLabel: "release-tags",
        approvals: "1 approval",
        principals: [{ name: "carol" }],
      },
    ],
  }

  const result = buildComparisonResult(base, compare, "v2 • latest")
  assert.deepEqual(result.changedMetadata, [
    "Trust setup",
    "File rules",
    "Root metadata",
  ])
  assert.deepEqual(result.stats, [
    { value: "2", label: "roles changed" },
    { value: "1", label: "rules added" },
    { value: "2 ↑", label: "threshold delta" },
    { value: "3", label: "principal changes" },
  ])
  assert.equal(result.compareGraph.lanes.length, 2)
  assert.equal(result.compareGraph.lanes[1].status, "added")
})
