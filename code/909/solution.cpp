#include <iostream>

constexpr long long mod = 1000000000;

long long f(long long x) {
    return x*(x+1) % mod;
}

long long h(long long x) {
    return f(f(x*f(x) % mod));
}

long long solve() {
    return h(h(1));
}

int main() {
    std::cout << solve() << '\n';
}
