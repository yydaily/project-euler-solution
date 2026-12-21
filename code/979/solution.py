def solve(half):
    graph = [[] for _ in range(8)]

    def link(u, v):
        graph[u].append(v)
        graph[v].append(u)

    for i in range(1, 8):
        link(0, i)
    first = 1
    for _ in range(1, half):
        end = len(graph)
        for i in range(first, end):
            link(i, i+1 if i+1 < end else first)
        for i in range(first, end):
            # All but the first vertex already have the previous shared child.
            parents = len(graph[i])-2-int(i != first)
            for _ in range(3-parents):
                graph.append([])
                link(i, len(graph)-1)
            graph.append([])
            link(i, len(graph)-1)
            link(i+1 if i+1 < end else first, len(graph)-1)
        first = end

    ways = [0]*len(graph)
    ways[0] = 1
    for _ in range(half):
        following = [0]*len(graph)
        for i, count in enumerate(ways):
            if count:
                for v in graph[i]:
                    following[v] += count
        ways = following
    return sum(v*v for v in ways)


if __name__ == "__main__":
    print(solve(10))
