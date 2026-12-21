#include <iostream>
#include <vector>
#include <algorithm>
long long solve(int n) {
    std::vector<long long> ways(n+1), prev(n+1), row(n+1);
    prev[0] = 1;
    std::fill(ways.begin(), ways.end(), 1);
    long long unfair = 0;
    for (int k = 1; k <= n; ++k) {
        long long prefix = 0;
        for (int s = 1; s <= n; ++s) {
            ways[s] += ways[s-1];
            prefix += prev[s-1];
            row[s] = prefix - (s >= 2 ? prev[s-2] : 0);
        }
        // k runs of each color or k runs versus k-1.
        unfair += 2*row[n]*(row[n]+prev[n]);
        prev = row;
    }
    return ways[n] - unfair;
}

int main() {
    std::cout << solve(26) << '\n';
}
