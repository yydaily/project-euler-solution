#include <iostream>
#include <vector>
using I = long long;
std::vector<std::vector<int>> graph;

void linkEdge(int u, int v) {
    graph[u].push_back(v);
    graph[v].push_back(u);
}

I solve(int half) {
    graph.clear();
    graph.resize(8);
    for (int i = 1; i <= 7; ++i) linkEdge(0,i);
    int first = 1;
    for (int depth = 1; depth < half; ++depth) {
        int end = graph.size();
        for (int i = first; i < end; ++i)
            linkEdge(i, i+1 == end ? first : i+1);
        for (int i = first; i < end; ++i) {
            int next = i+1 == end ? first : i+1;
            // Account for the two shared children, including the wraparound.
            int parents = graph[i].size()-2-(i == first ? 0 : 1);
            for (int j = 0; j < 3-parents; ++j) {
                int id = graph.size();
                graph.emplace_back();
                linkEdge(i,id);
            }
            int id = graph.size();
            graph.emplace_back();
            linkEdge(i,id);
            linkEdge(next,id);
        }
        first = end;
    }
    int size = graph.size();
    std::vector<I> ways(size);
    ways[0] = 1;
    for (int step = 0; step < half; ++step) {
        std::vector<I> next(size);
        for (int i = 0; i < size; ++i)
            if (ways[i] != 0)
                for (int v : graph[i]) next[v] += ways[i];
        ways.swap(next);
    }
    I total = 0;
    for (I value : ways) total += value*value;
    return total;
}

int main() {
    std::cout << solve(10) << '\n';
}
