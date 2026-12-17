// Copyright 2026 The FinFocus Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

/** Page size the iterator uses when the request leaves it unset (the Go SDK's DefaultPageSize). */
const DEFAULT_PAGE_SIZE = 50;

/** Consecutive empty pages that still carry a token before the iterator gives up. */
const MAX_EMPTY_PAGES = 10;

export interface PageRequest {
  pageSize: number;
  pageToken: string;
}

export interface PageResponse {
  nextPageToken: string;
}

export interface CursorPageRequest {
  pageSize: number;
  cursor: string;
}

export interface CursorPageResponse {
  nextCursor: string;
}

async function* walkOpaquePages<TReq extends { pageSize: number }, TResp, TItem>(
  request: TReq,
  fetchPage: () => Promise<TResp>,
  items: (page: TResp) => readonly TItem[],
  getNextToken: (page: TResp) => string,
  setNextToken: (req: TReq, token: string) => void,
): AsyncGenerator<TItem, void, unknown> {
  if (request.pageSize == null || request.pageSize === 0) {
    request.pageSize = DEFAULT_PAGE_SIZE;
  }
  const seenTokens = new Set<string>();
  let emptyPages = 0;
  for (;;) {
    const response = await fetchPage();
    const nextToken = getNextToken(response) ?? "";
    if (nextToken !== "" && seenTokens.has(nextToken)) {
      throw new Error("Pagination safety: repeated page token");
    }
    if (nextToken !== "") {
      seenTokens.add(nextToken);
    }
    const page = items(response);
    if (page.length === 0 && nextToken !== "") {
      emptyPages++;
      if (emptyPages >= MAX_EMPTY_PAGES) {
        throw new Error(`Pagination safety: exceeded ${MAX_EMPTY_PAGES} consecutive empty pages`);
      }
    } else {
      emptyPages = 0;
    }
    yield* page;
    if (nextToken === "") {
      return;
    }
    setNextToken(request, nextToken);
  }
}

export async function* followPages<TReq extends PageRequest, TResp extends PageResponse, TItem>(
  request: TReq,
  fetchPage: () => Promise<TResp>,
  items: (page: TResp) => readonly TItem[],
): AsyncGenerator<TItem, void, unknown> {
  yield* walkOpaquePages(
    request,
    fetchPage,
    items,
    (page) => page.nextPageToken,
    (req, token) => {
      req.pageToken = token;
    },
  );
}

export async function* followCursorPages<TReq extends CursorPageRequest, TResp extends CursorPageResponse, TItem>(
  request: TReq,
  fetchPage: () => Promise<TResp>,
  items: (page: TResp) => readonly TItem[],
): AsyncGenerator<TItem, void, unknown> {
  yield* walkOpaquePages(
    request,
    fetchPage,
    items,
    (page) => page.nextCursor,
    (req, token) => {
      req.cursor = token;
    },
  );
}
