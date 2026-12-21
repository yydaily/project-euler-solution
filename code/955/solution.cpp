#include <iostream>
#include <vector>
using I = long long;

std::vector<I> divisors(I n) {
    std::vector<I> factors = {1};
    for (I p = 2; p*p <= n; p += (p == 2 ? 1 : 2)) {
        int base = factors.size();
        I power = 1;
        while (n % p == 0) {
            power *= p;
            n /= p;
            for (int i = 0; i < base; ++i)
                factors.push_back(factors[i] * power);
        }
    }
    if (n > 1) {
        int base = factors.size();
        for (int i = 0; i < base; ++i)
            factors.push_back(factors[i] * n);
    }
    return factors;
}

I solve(int target) {
    I k = 2, index = 0;
    for (int step = 1; step < target; ++step) {
        I a = 1, b = 1;
        auto other = divisors(k+1);
        for (I x : divisors(k)) {
            for (I y : other) {
                if (x > (k-1)/y || x*y <= a*b) continue;
                if (x*y % 2 == 1 || (k/x % 2 == 1 && (k+1)/y % 2 == 1)) {
                    a = x;
                    b = y;
                }
            }
        }
        I d = a*b;
        I quotient = (k/a)*((k+1)/b);
        k = (quotient+d-1)/2;
        index += k-d;
    }
    return index;
}

int main() {
    std::cout << solve(70) << '\n';
}
