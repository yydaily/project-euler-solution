#include <iostream>

constexpr long long mod = 1000000000;

long long f(long long x) {
    return x*(x+1) % mod;
}

long long solve() {
    int x = 42;
    long long base = f(x), value = 1;
    for (int e = x; e > 0; e /= 2) {
        if (e % 2 == 1) value = value*base % mod;
        base = base*base % mod;
    }
    return f(f(value));
}

int main() {
    std::cout << solve() << '\n';
}
