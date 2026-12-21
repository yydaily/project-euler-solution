#include <iostream>

long long solve() {
    long long n = 1;
    for (int i = 0; i < 10; ++i) n *= 7;
    long long total = n * (n-1) / 2;
    for (int d = 1; d <= 7; ++d) {
        for (int k = 0; ; ++k) {
            long long capacity = 1LL << k;
            if (k > d) capacity -= (1LL << (k-d)) - 1 - (k-d);
            if (capacity >= n) break;
            total += n - capacity;
        }
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
