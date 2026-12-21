#include <iostream>

using Int = long long;
constexpr Int mod = 1000062031;

Int power(Int e) {
    Int a = 2, result = 1;
    while (e > 0) {
        if (e % 2 == 1) result = result * a % mod;
        a = a * a % mod;
        e /= 2;
    }
    return result;
}

Int solve() {
    const Int k = 1000000000000000031LL, t = 100000000000031LL;
    const int r = 62;
    Int row[r+1] = {1};
    for (int i = 1; i <= r; ++i)
        for (int j = i; j >= 1; --j) row[j] += row[j-1];

    Int number = 0, sum = 0, higher = 0;
    for (int j = r; j >= 0; --j) {
        for (int b = 62; b >= 0; --b) {
            if (((row[j] >> b) & 1) == 0) continue;
            Int i = j*t + b;
            Int bit = power(i);
            number = (number + bit) % mod;
            sum = (sum + (k-i-2*higher) % mod * bit) % mod;
            ++higher;
        }
    }
    Int correction = (2*higher-k-2) % mod;
    return ((power(k)+1) * sum % mod + number * correction % mod + mod) % mod;
}

int main() {
    std::cout << solve() << '\n';
}
