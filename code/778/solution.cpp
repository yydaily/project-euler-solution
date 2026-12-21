#include <iostream>
#include <vector>
#include <iomanip>
#include <array>
#include <algorithm>

const long long MOD = 1000000009;
using Digits = std::array<long long,10>;

Digits combine(const Digits& a, const Digits& b) {
    Digits c{};
    for (int i = 0; i < 10; ++i)
        for (int j = 0; j < 10; ++j) {
            int k = i*j%10;
            c[k] = (c[k] + a[i]*b[j]) % MOD;
        }
    return c;
}

long long solve(int r, long long m) {
    long long total = 0;
    for (long long place = 1; place <= m; place *= 10) {
        long long full = (m+1)/(10*place), rest = (m+1)%(10*place);
        Digits freq{}, dist{};
        for (int d = 0; d < 10; ++d) {
            long long extra = rest - d*place;
            freq[d] = full*place + (extra < 0 ? 0 : std::min(extra, place));
        }
        dist[1] = 1;
        for (int e = r; e > 0; e /= 2) {
            if (e%2 == 1) dist = combine(dist, freq);
            freq = combine(freq, freq);
        }
        for (int d = 1; d < 10; ++d)
            total = (total + place*d*dist[d]) % MOD;
    }
    return total;
}

int main() {
    std::cout << solve(234567,765432) << '\n';
}
