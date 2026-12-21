#include <iostream>

long long solve(int n) {
    const long long mod = 1234567891;
    long long result = n >= 3 ? 2 : 1;  // Only M(3) differs from 1 at odd periods.
    long long a = 0, b = 1;
    for (int k = 1; k <= n/2; ++k) {
        long long next = (a+b)%mod;
        long long factor = k%2 == 0 ? b : (a+next)%mod;
        result = result*factor%mod;
        a = b;
        b = next;
    }
    return result;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
