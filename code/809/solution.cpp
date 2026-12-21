#include <iostream>

constexpr long long MOD = 1000000000000000LL;

long long powerOfTwo(long long e) {
    __int128 value = 1, base = 2;
    while (e > 0) {
        if (e%2) value = value*base%MOD;
        base = base*base%MOD;
        e /= 2;
    }
    return (long long)value;
}

long long solve() {
    // From height 4 the residue is fixed modulo 2^15.
    // Each additional level fixes one more factor of 5.
    long long tower = 1;
    for (int h = 1; h <= 4+15; ++h) tower = powerOfTwo(tower);
    return (tower+MOD-3)%MOD;
}

int main() {
    std::cout << solve() << '\n';
}
