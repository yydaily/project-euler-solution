#include <iostream>
#include <vector>
#include <cmath>

long long solve(int base, int exponent) {
    double limit = exponent*std::log(base);
    int bound = (int)(limit/std::log(2))+1;
    std::vector<char> composite(bound+1);
    std::vector<int> primes;
    for (int p = 2; p <= bound; ++p) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= bound/p) {
            for (int j = p*p; j <= bound; j += p) composite[j] = true;
        }
    }

    long long total = 0;
    int j = (int)primes.size()-1;
    for (int i = 0; i < j; ++i) {
        int p = primes[i];
        double logP = std::log(p);
        while (j > i && primes[j]*logP + p*std::log(primes[j]) > limit) --j;
        total += j-i;
    }
    return total;
}

int main() {
    std::cout << solve(800800, 800800) << '\n';
}
