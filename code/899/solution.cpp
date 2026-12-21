#include <iostream>

long long solve() {
    long long n = 1;
    for (int i = 0; i < 17; ++i) n *= 7;
    long long sum = 0, bit = 1, j = 0;
    for (long long m = n+1; m > 0; m >>= 1) {
        if ((m & 1) != 0) sum += j * bit;
        bit *= 2;
        ++j;
    }
    return sum - (j-1);
}

int main() {
    std::cout << solve() << '\n';
}
