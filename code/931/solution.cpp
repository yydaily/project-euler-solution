#include <iostream>
#include <cmath>
#include <vector>
#include <algorithm>
const long long mod = 715827883;

long long triangle(long long x) {
    x %= mod;
    return x*(x+1)/2 % mod;
}

long long solve(long long n) {
    int r = int(std::sqrt(n)), h = int(n/(r+1));
    std::vector<long long> counts(r+h+1), sums(r+h+1);
    for (int i = 1; i <= r+h; ++i) {
        long long x = i <= r ? i : n/(i-r);
        counts[i] = x-1;
        sums[i] = triangle(x)-1;
    }

    long long answer = 0;
    for (int p = 2; p <= r; ++p) {
        if (counts[p] == counts[p-1]) continue;
        long long c = counts[p-1], s = sums[p-1];
        long long square = 1LL*p*p;
        int end = int(std::min<long long>(h, n/square));
        for (int i = 1; i <= end; ++i) {
            long long j = 1LL*i*p;
            int k = j <= h ? r+int(j) : int(n/j);
            counts[r+i] -= counts[k]-c;
            sums[r+i] = (sums[r+i] - p*(sums[k]-s)) % mod;
        }
        for (int i = r; i >= square; --i) {
            counts[i] -= counts[i/p]-c;
            sums[i] = (sums[i] - p*(sums[i/p]-s)) % mod;
        }

        long long x = n/p;
        answer += (p-2)*triangle(x);
        for (x /= p; x > 0; x /= p) answer += (p-1)*triangle(x);
        answer %= mod;
    }

    // All primes above sqrt(n) occur only to the first power.
    for (int i = 1; i <= h; ++i) {
        int j = r+i, k = i < h ? j+1 : r;
        long long weight = sums[j]-sums[k] - 2*(counts[j]-counts[k]);
        answer = (answer + weight % mod * triangle(i)) % mod;
    }
    return (answer+mod) % mod;
}

int main() {
    std::cout << solve(1000000000000) << '\n';
}
