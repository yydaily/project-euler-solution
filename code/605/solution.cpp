#include <iostream>
#include <vector>
#include <iomanip>
#include <stdexcept>

long long power2(int exp, long long mod) {
    long long value = 1, base = 2;
    while (exp > 0) {
        if ((exp & 1) != 0) value = value*base%mod;
        base = base*base%mod;
        exp >>= 1;
    }
    return value;
}

long long solve() {
    const int n = 100000007, k = 10007;
    const long long mod = 100000000;
    // D = 2^n-1 is 1 modulo n, so no reduction is needed.
    if (power2(n, n) != 2) throw std::runtime_error("reduction needed");
    long long d = (power2(n, mod)-1+mod)%mod;
    long long num = power2(n-k, mod)*(((k-1)*d+n)%mod)%mod;
    return num*d%mod*d%mod;
}

int main() {
    std::cout << std::setw(8) << std::setfill('0') << solve() << '\n';
}
