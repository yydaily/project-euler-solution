#include <iostream>
#include <vector>
#include <iomanip>

const long long MOD = 1000000000;

long long solve(int n) {
    std::vector<long long> a(n+1), b(n+1), parts(n+1);
    a[0] = b[0] = parts[0] = 1;
    // Build A(z) and A(z^2) from restricted partition counts.
    for (int k = 1; k*k <= n; k++) {
        int sign = k%2 == 0 ? 1 : -1;
        for (int i = k; i <= n-k*k; i++)
            parts[i] = (parts[i]+parts[i-k])%MOD;
        for (int i = k*k; i <= n; i++) {
            long long term = sign*parts[i-k*k];
            a[i] += term;
            if (i+k <= n) b[i+k] += term;
        }
    }

    std::vector<long long> num(n+1), den(n+1);
    for (int i = 1; i <= n; i++) {
        num[i] = (2*b[i]-2*a[i]-b[i-1])%MOD;
        den[i] = (b[i]-2*num[i])%MOD;
    }
    // Series division. Eight products fit in a signed 64-bit word.
    for (int i = 1; i <= n; i++) {
        long long value = 3*num[i];
        for (int j = 1; j < i; j++) {
            value -= den[j]*num[i-j];
            if (j%8 == 0) value %= MOD;
        }
        num[i] = value%MOD;
    }
    return (num[n]+MOD)%MOD;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(20000) << '\n';
}
