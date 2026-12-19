#include <array>
#include <iomanip>
#include <iostream>
using namespace std;
using Poly = array<long long, 9>;
constexpr long long MOD = 1000000000;
// f(1)..f(9), and x^9 reduced modulo (x^6-2x^3-x^2+1)(x-1)^2(x-2).
constexpr Poly initial{0, 0, 0, 2, 7, 19, 47, 108, 236};
constexpr Poly reduceX{2, -5, 2, 0, 6, -7, 4, -5, 4};

Poly multiply(const Poly& a, const Poly& b) {
    long long c[17]{};
    for (int i = 0; i < 9; ++i)
        for (int j = 0; j < 9; ++j)
            c[i+j] = (c[i+j] + a[i]*b[j]) % MOD;
    for (int i = 16; i >= 9; --i)
        for (int j = 0; j < 9; ++j)
            c[i-9+j] = (c[i-9+j] + c[i]*reduceX[j]) % MOD;
    Poly result{};
    for (int i = 0; i < 9; ++i) result[i] = c[i];
    return result;
}

long long solve(long long n) {
    Poly result{1}, power{0, 1};
    for (long long e = n-1; e; e /= 2) {
        if (e % 2) result = multiply(result, power);
        power = multiply(power, power);
    }
    long long sum = 0;
    for (int i = 0; i < 9; ++i) sum += result[i] * initial[i];
    return (sum % MOD + MOD) % MOD;
}

int main() {
    cout << setfill('0') << setw(9) << solve(1000000000000000000LL) << '\n';
}
