#include <array>
#include <fstream>
#include <iostream>
#include <map>
#include <vector>

int main() {
    constexpr int n = 500;
    std::array<int, 2> edges[n+1]{};
    for (int c = 0; c < 2; ++c) {
        std::ifstream in(c ? "0673_desks.txt" : "0673_beds.txt");
        if (!in) return 1;
        int x, y;
        char comma;
        while (in >> x >> comma >> y) edges[x][c] = y, edges[y][c] = x;
    }
    std::map<std::array<int, 3>, int> copies;
    bool seen[n+1]{};
    long long ans = 1;
    for (int s = 1; s <= n; ++s) {
        if (seen[s]) continue;
        std::vector<int> stack{s};
        int size = 0, degree[2]{};
        while (!stack.empty()) {
            int x = stack.back();
            stack.pop_back();
            if (seen[x]) continue;
            seen[x] = true;
            ++size;
            for (int c = 0; c < 2; ++c) {
                if (!edges[x][c]) continue;
                ++degree[c];
                stack.push_back(edges[x][c]);
            }
        }
        int count = ++copies[{size, degree[0], degree[1]}];
        int ways = degree[0]+degree[1] == 2*size ? size : 2-size%2;
        ans = ans * count * ways % 999999937;
    }
    std::cout << ans << '\n';
}
