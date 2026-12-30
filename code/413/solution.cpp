#include <iostream>
#include <unordered_map>
#include <vector>

int rotate(int s, int r, int d) {
    return (((unsigned)s << r) | (s >> (d - r))) & ((1 << d) - 1);
}

long long count(int d) {
    int mask = (1 << d) - 1;
    std::vector<int> image(mask + 1);
    std::vector<int> multiple(mask + 1);
    for (int s = 1; s <= mask; ++s) {
        int t = s & (s - 1);
        int bit = 1 << (10 * __builtin_ctz(s) % d);
        image[s] = image[t] | bit;
        multiple[s] = multiple[t] | (image[t] & bit);
    }
    if (d % 2 && d % 5) {
        // For k distinct residues, process prefixes of lengths k-1 then k.
        std::vector<std::vector<int>> layers(d + 1);
        for (int s = 1; s <= mask; s += 2) layers[__builtin_popcount(s)].push_back(s);
        std::vector<long long> dp[2] = {
            std::vector<long long>(1 << (d - 1)), std::vector<long long>(1 << (d - 1))};
        dp[0][0] = 1;
        for (int k = 1; k <= d; ++k) {
            for (int hit = 0; hit <= 1; ++hit) {
                for (int s : layers[k]) {
                    long long ways = dp[hit][s >> 1];
                    if (!ways) continue;
                    for (int digit = (k == 1 || hit); digit < 10; ++digit) {
                        int a = rotate(s, digit % d, d);
                        int used = hit + (a & 1);
                        if (used <= 1) dp[used][image[a] >> 1] += ways;
                    }
                }
            }
        }
        return dp[1][mask >> 1];
    }

    // Two d-bit masks and one flag for an earlier divisible substring.
    std::unordered_map<long long, long long> dp;
    dp[1] = 1;
    for (int pos = 0; pos < d; ++pos) {
        std::unordered_map<long long, long long> next;
        for (auto [key, ways] : dp) {
            int seen = (int)key & mask, twice = (int)(key >> d) & mask;
            int hit = (int)(key >> (2 * d));
            for (int digit = pos == 0 ? 1 : 0; digit < 10; ++digit) {
                int r = digit % d;
                int a = rotate(seen, r, d), b = rotate(twice, r, d);
                int used = hit + (a & 1);
                if ((b & 1) != 0 || used > 1) continue;
                int scaled = image[a];
                int repeated = used == 1 ? 0 : multiple[a] | image[b] | (scaled & 1);
                long long dest = (scaled | 1) | ((long long)repeated << d) | ((long long)used << (2 * d));
                next[dest] += ways;
            }
        }
        dp.swap(next);
    }
    long long total = 0;
    for (auto [key, ways] : dp)
        if ((key >> (2 * d)) != 0) total += ways;
    return total;
}

int main() {
    long long sum = 0;
    for (int d = 1; d <= 19; ++d) sum += count(d);
    std::cout << sum << '\n';
}
