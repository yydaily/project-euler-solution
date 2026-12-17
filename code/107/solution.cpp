#include <algorithm>
#include <fstream>
#include <iostream>
#include <limits>
#include <sstream>
#include <string>
#include <vector>

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/107/in");

    // The repository has a size header and zeros. The original CSV uses dashes.
    std::vector<std::vector<int>> graph;
    std::string line;
    while (std::getline(input, line)) {
        std::replace(line.begin(), line.end(), ',', ' ');
        std::replace(line.begin(), line.end(), '-', '0');
        std::istringstream row(line);
        std::vector<int> weights;
        for (int w; row >> w;)
            weights.push_back(w);
        if (weights.size() > 1)
            graph.push_back(weights);
    }
    int n = graph.size();
    if (!n)
        return 1;
    int saving = 0;
    for (int i = 0; i < n; ++i) {
        if (graph[i].size() != graph.size())
            return 1;
        for (int j = 0; j < i; ++j)
            saving += graph[i][j];
    }

    // Prim's algorithm: cost[v] is the cheapest edge from the tree to v.
    constexpr int inf = std::numeric_limits<int>::max();
    std::vector<int> cost(n, inf);
    std::vector<bool> used(n);
    cost[0] = 0;
    for (int step = 0; step < n; ++step) {
        int u = -1;
        for (int v = 0; v < n; ++v)
            if (!used[v] && (u < 0 || cost[v] < cost[u]))
                u = v;
        if (cost[u] == inf)
            return 1;
        used[u] = true;
        saving -= cost[u];
        for (int v = 0; v < n; ++v)
            if (!used[v] && graph[u][v] > 0)
                cost[v] = std::min(cost[v], graph[u][v]);
    }
    std::cout << saving << '\n';
}
