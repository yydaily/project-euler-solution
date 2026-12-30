#include <iostream>
#include <vector>
#include <cstdlib>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long power(long long base, int exp, long long mod) {
    long long result = 1;
    while (exp > 0) {
        if ((exp & 1) != 0) result = result*base % mod;
        base = base*base % mod;
        exp >>= 1;
    }
    return result;
}

long long solve(int n) {
    long long total = 0;
    for (int m = 2; m < n; ++m) {
        long long mod = 7*m + 10;
        // The difference is coprime to 3. Use the residue of 4/3.
        while (mod%3 == 0) mod /= 3;
        long long r = (4+(3-mod%3)*mod)/3;
        long long value = 2*power(r, m-1, mod)-1;
        total += 6*gcd(mod, std::abs(value));
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
