#include <iostream>
#include <vector>
using I = long long;
std::vector<int> primes;

I visit(I n, int start, I a, I b, I c) {
    I total = n*a;
    for (int i = start; i < (int)primes.size(); ++i) {
        int p = primes[i];
        if (p > n) break;
        if (p%3 == 1) total += visit(n/p, i+1, c-a, a-b, b-c);
        else total += visit(n/p, i+1, b-a, c-b, a-c);
    }
    return total;
}

I solve(I n, int bound) {
    primes.clear();
    for (int p = 2; p <= bound; ++p) {
        bool prime = p != 3;
        for (int j = 2; j*j <= p; ++j)
            if (p%j == 0) prime = false;
        if (prime) primes.push_back(p);
    }
    return visit(n, 0, 1, 0, 0);
}

int main() {
    std::cout << solve(1000000000000000000, 120) << '\n';
}
