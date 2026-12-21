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
    for (int i = 1; i <= r; ++i) {
        loss[i] = best - primes[k-1-i];
        for (int j = 1; j <= i/2; ++j)
            loss[i] = std::min(loss[i], loss[j] + loss[i-j]);
    }
    return (long long)n * best - loss[r];
}

int main() {
    std::cout << solve(7000) << '\n';
}
