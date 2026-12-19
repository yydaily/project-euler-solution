#include <iostream>
#include <vector>

const long long MOD = 1234567890;

long long solve(long long n) {
    long long cnt[64];
    int size = 0;
    for (long long x = n; x > 0; x /= 2) cnt[size++] = (x-x/2)%MOD;

    long long v = n%MOD;
    long long winning = v*v%MOD*v%MOD;
    for (int i = 0; i < size; i++) {
        for (int j = 0; j < size; j++) {
            int k = i^j; // Only this third value gives a losing position.
            if (k < size) winning = (winning-cnt[i]*cnt[j]%MOD*cnt[k])%MOD;
        }
    }
    return (winning+MOD)%MOD;
}

int main() {
    std::cout << solve(123456787654321LL) << '\n';
}
