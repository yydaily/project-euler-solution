#include <iostream>
#include <algorithm>
#include <vector>
long long solve(int n) {
    std::vector<int> value(n+1);
    std::vector<std::vector<long long>> ways(n+1, std::vector<long long>(2*n+1));
    ways[0][n] = 1;
    for (int k = 1; k <= n; ++k) {
        int child = 2*value[(k-1)/2];
        value[k] = k%2 == 1 ? std::max(0, child+1) : std::min(0, child-1);
        for (int s = k; s <= n; ++s)
            for (int v = k-s; v <= s-k; ++v)
                ways[s][n+v+value[k]] += ways[s-k][n+v];
    }
    long long answer = 0;
    for (int i = 0; i <= n; ++i) answer += ways[n][i];
    return answer;
}

int main() {
    std::cout << solve(300) << '\n';
}
