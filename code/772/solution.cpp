#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

long long solve(int k) {
    long long total = 2;
    while (total <= k) total *= 2;
    int root = (int) std::sqrt(k);
    std::vector<bool> base((root+1)/2);
    std::vector<int> primes;
    for (int p = 3; p <= root; p += 2) {
        if (base[p/2]) continue;
        primes.push_back(p);
        for (int j = p*p/2; j < (int)base.size(); j += p) base[j] = true;
        long long power = p;
        while (power*p <= k) power *= p;
        total = total*power % 1000000007;
    }

    // Each surviving odd number above sqrt(k) contributes exactly once.
    int stop = (k+1)/2, block = std::max(root, 1 << 16);
    std::vector<char> composite(block);
    for (int lo = (int)base.size(); lo < stop; lo += block) {
        int hi = std::min(stop, lo+block);
        std::fill(composite.begin(), composite.begin()+(hi-lo), 0);
        for (int p : primes) {
            if (p*p/2 >= hi) break;
            int first = std::max(p*p/2-lo, (p/2-lo%p+p)%p);
            for (int j = first; j < hi-lo; j += p) composite[j] = true;
        }
        for (int j = lo; j < hi; ++j)
            if (!composite[j-lo]) total = total*(2*j+1) % 1000000007;
    }
    return total;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
