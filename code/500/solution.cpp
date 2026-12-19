#include <iostream>
#include <vector>
#include <cmath>
#include <stdexcept>

const int MOD = 500500507;

long long solve(int count) {
    int limit = 16*count;
    int root = (int)std::sqrt(limit);
    std::vector<bool> excluded(limit+1);
    for (int p = 2; p <= root; p++) {
        if (excluded[p]) continue;
        for (int j = p*p; j <= limit; j += p) excluded[j] = true;
    }

    // Visit primes in reverse so newly marked powers are never used as bases.
    for (int p = root; p >= 2; p--) {
        if (excluded[p]) continue;
        for (long long power = (long long)p*p; power <= limit; power *= power)
            excluded[(int)power] = false;
    }

    long long result = 1;
    for (int i = 2; i <= limit; i++) {
        if (excluded[i]) continue;
        result = result*i%MOD;
        if (--count == 0) return result;
    }
    throw std::runtime_error("sieve bound too small");
}

int main() {
    std::cout << solve(500500) << '\n';
}
