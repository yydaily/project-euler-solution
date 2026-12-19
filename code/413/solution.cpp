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
