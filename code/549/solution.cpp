#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

long long subtotal(int n, int x, int need, int start, const std::vector<int>& primes,
                   const std::vector<std::vector<int>>& cost, const std::vector<long long>& small,
                   const std::vector<long long>& large, const std::vector<int>& count) {
    long long total = need;
    int last = primes[start-1];
    if (x <= last) return total;
    int root = (int)std::sqrt(x);
    // A prime above sqrt(x) is necessarily the final factor.
    int low = std::max(last, root);
    int mid = std::min(x, std::max(low, need));
    long long sx = x < (int)small.size() ? small[x] : large[n/x];
    total += sx - small[mid] + (long long)need*(count[mid]-count[low]);
    for (int i = start; i < (int)primes.size() && primes[i] <= root; ++i) {
        int p = primes[i], e = 1;
        for (int q = x/p; q > 0; q /= p, ++e)
            total += subtotal(n, q, std::max(need, cost[p][e]), i+1,
                              primes, cost, small, large, count);
    }
    return total;
}

long long solve(int n) {
    if (n < 2) return 0;
    int root = (int)std::sqrt(n);
    std::vector<std::vector<int>> cost(root+1, std::vector<int>(28));
    std::vector<int> primes{1}, count(root+1);
    std::vector<long long> small(root+1), large(root+1);
    for (int i = 1; i <= root; ++i) {
        long long x = n/i;
        small[i] = (long long)i*(i+1)/2-1;
        large[i] = x*(x+1)/2-1;
    }
    for (int p = 2; p <= root; ++p) {
        count[p] = count[p-1];
        if (small[p] == small[p-1]) continue;
        primes.push_back(p);
        ++count[p];
        // Sieve prime sums at all small arguments and all quotients n/i.
        long long base = small[p-1];
        int end = std::min(root, n/(p*p));
        for (int i = 1; i <= end; ++i) {
            int j = i*p;
            long long s = j <= root ? large[j] : small[n/j];
            large[i] -= p*(s-base);
        }
        for (int i = root; i >= p*p; --i)
            small[i] -= p*(small[i/p]-base);

        // At m = j*p the exponent in m! rises by 1+v_p(j).
        int power = 1, e = 0;
        for (int j = 1; power <= n/p; ++j) {
            int t = j;
            while (power <= n/p) {
                power *= p;
                cost[p][++e] = j*p;
                if (t%p != 0) break;
                t /= p;
            }
        }
    }
    return subtotal(n, n, 0, 1, primes, cost, small, large, count);
}

int main() {
    std::cout << solve(100000000) << '\n';
}
