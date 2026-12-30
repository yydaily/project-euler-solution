#include <iostream>
#include <vector>
#include <cmath>
#include <algorithm>

long long solve(long long n) {
    const long long mod = 1000000007;
    int r = (int) std::sqrt(n);
    int size = r + (int) (n / (r + 1));
    std::vector<long long> ways(size + 1), lengths(size + 1);
    for (long long d = r; d >= 2; --d) {
        for (int y = (int)d; y <= r/d; ++y) {
            long long single = y - d + 1;
            long long dw = single + ways[y];
            long long dl = 2*single + ways[y] + lengths[y];
            int end = std::min(r+1, (int)((y+1)*d));
            for (int i = (int)(y*d); i < end; ++i) {
                ways[i] += dw;
                lengths[i] += dl;
            }
        }
        for (int q = (int)std::min((long long)(size-r), n/(d*d)); q > 0; --q) {
            int i = size + 1 - q;
            long long denom = q*d;
            long long y = n/denom;
            int j = (int)(y <= r ? y : size + 1 - denom);
            long long single = y - d + 1;
            ways[i] += single + ways[j];
            lengths[i] += 2 * single + ways[j] + lengths[j];
        }
    }
    long long k = n % mod;
    long long result = k * k + ways[size] % mod * (k + 1) - lengths[size];
    return (result % mod + mod) % mod;
}

int main() {
    std::cout << solve(10000000000LL) << '\n';
}
