#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

long long divisorSum(long long n, const std::vector<long long>& small) {
    if (n < int(small.size())) return small[(int)n];
    long long root = (long long)std::sqrt(n);
    while ((root+1)*(root+1) <= n) ++root;
    while (root*root > n) --root;
    long long total = 0;
    for (long long i = 1; i <= root; ++i) total += n/i;
    return 2*total-root*root;
}

long long visit(long long bound, int start, const std::vector<int>& primes, const std::vector<long long>& small) {
    long long result = divisorSum(bound, small);
    for (int i = start; i < int(primes.size()); ++i) {
        long long p = primes[i];
        if (p*p > bound) break;
        // At exponent e >= 2 the local convolution weight is 2^(e-2).
        long long weight = 1;
        for (long long q = bound/(p*p); q > 0; q /= p) {
            if (q < p) {
                result += weight*small[q];
                break;
            }
            result += weight*visit(q, i+1, primes, small);
            weight *= 2;
        }
    }
    return result;
}

long long solve(long long n) {
    int root = (int)std::sqrt(n);
    std::vector<bool> composite(root+1);
    std::vector<int> primes;

    for (int p = 2; p <= root; ++p) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= root/p)
            for (int j = p*p; j <= root; j += p) composite[j] = true;
    }
    int size = std::min(root, 1000000);
    std::vector<long long> small(size+1);
    for (int i = 1; i*i <= size; ++i) {
        ++small[i*i];
        for (int j = i*i+i; j <= size; j += i) small[j] += 2;
    }
    for (int i = 1; i <= size; ++i) small[i] += small[i-1];
    return visit(n, 0, primes, small);
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
