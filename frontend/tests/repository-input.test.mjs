import test from "node:test"
import assert from "node:assert/strict"

import {
  parseLocalRepositoryInput,
  parseRemoteRepositoryInput,
} from "../lib/repository-input.ts"

test("parseRemoteRepositoryInput strips trailing slashes when deriving repository name", () => {
  const result = parseRemoteRepositoryInput("https://github.com/gittuf/gittuf/")
  assert.equal(result.ok, true)
  if (result.ok) {
    assert.equal(result.platform, "GitHub")
    assert.equal(result.normalizedUrl, "https://github.com/gittuf/gittuf")
    assert.deepEqual(result.repository, {
      type: "remote",
      path: "https://github.com/gittuf/gittuf",
      name: "gittuf",
    })
  }
})

test("parseRemoteRepositoryInput normalizes scheme and .git suffix across supported hosts", () => {
  const gitlab = parseRemoteRepositoryInput("  gitlab.com/org/sub/my-repo.git/  ")
  assert.equal(gitlab.ok, true)
  if (gitlab.ok) {
    assert.equal(gitlab.platform, "GitLab")
    assert.equal(gitlab.normalizedUrl, "https://gitlab.com/org/sub/my-repo.git")
    assert.equal(gitlab.repository.name, "my-repo")
  }

  const bitbucket = parseRemoteRepositoryInput("https://bitbucket.org/team/app")
  assert.equal(bitbucket.ok, true)
  if (bitbucket.ok) {
    assert.equal(bitbucket.platform, "Bitbucket")
    assert.equal(bitbucket.repository.name, "app")
  }
})

test("parseRemoteRepositoryInput rejects empty, unsupported, and incomplete URLs", () => {
  assert.deepEqual(parseRemoteRepositoryInput("   "), {
    ok: false,
    error: "Please enter a repository URL.",
  })

  assert.deepEqual(parseRemoteRepositoryInput("https://example.com/org/repo"), {
    ok: false,
    error: "Please enter a GitHub, GitLab, or Bitbucket repository URL.",
  })

  assert.deepEqual(parseRemoteRepositoryInput("https://github.com/gittuf"), {
    ok: false,
    error: "Please enter a full repository URL (for example, github.com/owner/repository).",
  })

  assert.deepEqual(parseRemoteRepositoryInput("https://github.com/gittuf/.git"), {
    ok: false,
    error: "Please enter a valid repository name in the URL.",
  })
})

test("parseLocalRepositoryInput trims whitespace and handles POSIX and Windows paths", () => {
  const posix = parseLocalRepositoryInput("  /home/user/projects/gittuf/  ")
  assert.deepEqual(posix, {
    ok: true,
    repository: {
      type: "local",
      path: "/home/user/projects/gittuf/",
      name: "gittuf",
    },
  })

  const win = parseLocalRepositoryInput("C:\\Users\\dev\\repos\\visualizer\\")
  assert.deepEqual(win, {
    ok: true,
    repository: {
      type: "local",
      path: "C:\\Users\\dev\\repos\\visualizer\\",
      name: "visualizer",
    },
  })
})

test("parseLocalRepositoryInput rejects blank paths", () => {
  assert.deepEqual(parseLocalRepositoryInput("   "), {
    ok: false,
    error: "Please enter a local repository path.",
  })
})
