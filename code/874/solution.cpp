#include <iostream>
#include <algorithm>
#include <vector>
long long solve(int k) {
    std::vector<int> primes;
    for (int x = 2; (int)primes.size() <= k; ++x) {
        bool prime = true;
        for (int p : primes) {
            if (p*p > x) break;
            if (x % p == 0) {
                prime = false;
                break;
            }
        }
        if (prime) primes.push_back(x);
    }
    int n = primes[k], best = primes[k-1], r = (k - n % k) % k;
    std::vector<int> loss(r+1);
    std::vector<int> parts;
    for (int i = 1; i <= r; ++i) {
        int single = best - primes[k-1-i];
        int split = single+1;
        for (int j : parts) {
            if (2*j > i) break;
            split = std::min(split, loss[j]+loss[i-j]);
        }
        if (single < split) parts.push_back(i);
        loss[i] = std::min(single, split);
    }
    return (long long)n * best - loss[r];
}

int main() {
    std::cout << solve(7000) << '\n';
}
