#include <iostream>
#include <algorithm>
#include <vector>
long long solve(int n) {
    std::vector<int> value(n+1);
    std::vector<std::vector<long long>> ways(n+1, std::vector<long long>(n/2+1));
    ways[0][0] = 1;
    for (int k = 1; k <= n; ++k) {
        int child = 2*value[(k-1)/2];
        value[k] = k%2 == 1 ? std::max(0, child+1) : std::min(0, child-1);
        // Store score + floor(s/2), which never decreases when adding a pile.
        for (int s = k; s <= n; ++s) {
            int shift = s/2 - (s-k)/2 + value[k];
            int high = std::min(3*(s-k)/2, (n-s%2)/2-shift);
            for (int i = 0; i <= high; ++i)
                ways[s][i+shift] += ways[s-k][i];
        }
    }
    long long answer = 0;
    for (int i = 0; i <= n/2; ++i) answer += ways[n][i];
    return answer;
}

int main() {
    std::cout << solve(300) << '\n';
}
