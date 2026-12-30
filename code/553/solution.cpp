#include <iostream>
#include <vector>

const long long MOD = 1000000007;

std::vector<long long> multiply(const std::vector<long long>& a, const std::vector<long long>& b) {
    int size = a.size();
    std::vector<long long> out(size);
    for (int i = 0; i < size; ++i)
        for (int j = 0; j < size-i; ++j)
            out[i+j] = (out[i+j]+a[i]*b[j])%MOD;
    return out;
}

long long solve(int n, int k) {
    std::vector<long long> inv(n+1), exp(n+1), h(n+1);
    std::vector<long long> derivative(n+1), connected(n+1);
    inv[1] = exp[0] = h[0] = 1;
    long long families = 1, factorial = 1;
    for (int i = 1; i <= n; ++i) {
        if (i > 1) inv[i] = MOD-MOD/i*inv[(int)(MOD%i)]%MOD;
        exp[i] = exp[i-1]*inv[i]%MOD;
        factorial = factorial*i%MOD;
        families = 2*families*families%MOD;
        h[i] = families*exp[i]%MOD;
        // Coefficient comparison in z H' = H * (z log(H)').
        long long v = i*h[i];
        for (int j = 1; j < i; ++j) {
            v -= derivative[j]*h[i-j];
            if (j%8 == 0) v %= MOD;
        }
        derivative[i] = (v%MOD+MOD)%MOD;
        connected[i] = derivative[i]*inv[i]%MOD;
    }
    --connected[1]; // exclude an unused label
    std::vector<long long> power(n+1);
    if (k == 1) power = connected;
    else if (k == 2) power = multiply(connected, connected);
    else {
        // F = A/z, G = F^k. Compare coefficients in F*G' = k*F'*G.
        power[k] = 1;
        for (int i = 1; i <= n-k; ++i) {
            long long sum = 0, weighted = 0;
            for (int j = 1; j <= i; ++j) {
                long long term = connected[j+1]*power[k+i-j]%MOD;
                sum += term;
                weighted += j*term;
            }
            long long v = ((k+1)*(weighted%MOD)-i*(sum%MOD))%MOD;
            power[k+i] = (v+MOD)*inv[i]%MOD;
        }
    }
    long long total = 0;
    for (int i = 0; i <= n; ++i) total = (total+power[i]*exp[n-i])%MOD;
    return total*factorial%MOD*exp[k]%MOD;
}

int main() {
    std::cout << solve(10000, 10) << '\n';
}
