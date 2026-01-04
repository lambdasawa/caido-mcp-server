package caido

const (
	// RequestsQuery is the GraphQL query for listing requests
	RequestsQuery = `
query Requests($first: Int, $after: String, $filter: HTTPQL) {
  requests(first: $first, after: $after, filter: $filter) {
    edges {
      cursor
      node {
        id
        method
        host
        port
        path
        query
        isTls
        createdAt
        response {
          statusCode
          roundtripTime
        }
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}
`

	// RequestQuery is the GraphQL query for getting a single request by ID
	RequestQuery = `
query Request($id: ID!) {
  request(id: $id) {
    id
    method
    host
    port
    path
    query
    isTls
    raw
    createdAt
    response {
      statusCode
      raw
      roundtripTime
    }
  }
}
`

	// StartAuthenticationFlowMutation initiates the OAuth flow
	StartAuthenticationFlowMutation = `
mutation StartAuthenticationFlow {
  startAuthenticationFlow {
    request {
      id
      userCode
      verificationUrl
      expiresAt
    }
    error {
      __typename
    }
  }
}
`

	// RefreshAuthenticationTokenMutation refreshes the access token
	RefreshAuthenticationTokenMutation = `
mutation RefreshAuthenticationToken($refreshToken: Token!) {
  refreshAuthenticationToken(refreshToken: $refreshToken) {
    token {
      accessToken
      refreshToken
      expiresAt
    }
    error {
      __typename
    }
  }
}
`
)
