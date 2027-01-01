#include <iostream>
#include <vector>
#include <cmath>

long long solve(int base, int exponent) {
    double limit = exponent*std::log(base);
    int bound = (int)(limit/std::log(2))+1;
    std::vector<char> composite((bound+1)/2);
    int remaining = 0;
    for (int p = 3; p <= bound; p += 2) {
        if (composite[p/2]) continue;
        ++remaining;
        if (p <= bound/p)
            for (int j = p*p; j <= bound; j += 2*p) composite[j/2] = true;
    }

    // Count odd primes in (p, q] without storing a list of primes.
    long long total = 0;
    int q = bound%2 == 1 ? bound : bound-1;
    for (int p = 2; remaining > 0; p = p == 2 ? 3 : p+2) {
        if (p != 2) {
            if (composite[p/2]) continue;
            --remaining;
        }
        double logP = std::log(p);
        while (q > p) {
            if (!composite[q/2]) {
                double first = q*logP;
                if (first <= limit && first+p*std::log(q) <= limit) break;
                --remaining;
            }
            q -= 2;
        }
        total += remaining;
    }
    return total;
}

int main() {
    std::cout << solve(800800, 800800) << '\n';
}
