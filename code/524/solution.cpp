#include <iostream>
#include <vector>
#include <map>
#include <string>

std::map<std::pair<int,int>,std::string> memo;

// Store ranks as character codes so lexicographic comparison is direct.
std::string first(int n, int moves) {
    if (n == 1) return std::string(1, 1);
    auto key = std::make_pair(n, moves);
    if (memo.count(key)) return memo[key];
    std::string best;
    for (int r = 1; r <= n; ++r) {
        int left = moves - (r == n ? 0 : 1 << (r-1));
        if (left < 0 || left >= (1 << (n-2))) continue;
        auto prev = first(n-1, left);
        std::string word;
        for (int i = 0; i < n-1; ++i) {
            int x = prev[i];
            word.push_back((char)(x < r ? x : x+1));
        }
        word.push_back((char)r);
        if (best.empty() || word < best) best = word;

    }
    memo[key] = best;
    return best;
}

long long solve(long long k) {
    while (k%2 == 0) k /= 2;
    int n = 1;
    for (long long x = k; x > 0; x /= 2) ++n;
    auto perm = first(n, (int)k);
    long long rank = 0;
    for (int i = 0; i < n; i++) {
        rank *= n-i;
        for (int j = i+1; j < n; j++)
            if (perm[j] < perm[i]) ++rank;
    }
    return rank+1;
}

int main() {
    long long k = 1;
    for (int i = 0; i < 12; ++i) k *= 12;
    std::cout << solve(k) << '\n';
}
