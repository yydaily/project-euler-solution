#include <bitset>
#include <iostream>

// Sum 2^popcount(i) for 0 <= i < size.
long long prefix(long long size) {
    if (size == 0) return 0;
    long long half = size / 2;
    long long total = 3 * prefix(half);
    if (size % 2) total += 1LL << std::bitset<64>(half).count();
    return total;
}

int main() {
    std::cout << prefix((1'000'000'000'000LL + 3) / 4) << '\n';
}
