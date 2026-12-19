#include <iostream>
#include <vector>

long long solve(int digits) {
    const long long mod = 1000267129;
    std::vector<long long> allowed(1024);
    for (int mask = 1; mask < 1024; ++mask) {
        int size = __builtin_popcount(mask), first = size-(mask & 1);
        for (int j = 0; j < digits; ++j)
            allowed[mask] = (allowed[mask]*size + first)%mod;
    }
    auto exact = allowed;
    for (int bit = 1; bit < 1024; bit <<= 1)
        for (int mask = 0; mask < 1024; ++mask)
            if ((mask & bit) != 0)
                exact[mask] = (exact[mask] + mod - exact[mask ^ bit])%mod;

    long long total = allowed[1023], disjoint = 0;
    for (int mask = 1; mask < 1024; ++mask)
        disjoint = (disjoint + exact[mask]*allowed[1023 ^ mask])%mod;
    long long ordered = (total*(total-1) + mod - disjoint)%mod;
    return ordered*((mod+1)/2)%mod;
}

int main() {
    std::cout << solve(18) << '\n';
}
