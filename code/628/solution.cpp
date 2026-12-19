#include <iostream>
#include <vector>

long long solve(int n) {
    const int mod = 1008691207;
    long long factorial = 1, total = 1;
    for (int i = 1; i < n; ++i) {
        factorial = factorial*i % mod;
        total += factorial;
        if (total >= mod) total -= mod;
    }
    return ((n-3)*total+2) % mod;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
