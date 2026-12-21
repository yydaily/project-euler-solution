#include <iostream>
#include <vector>

constexpr int P = 10000019;
constexpr long long MOD = 1LL*P*P;
std::vector<long long> fac(P), inv(P);
std::vector<int> h(P);

long long mul(long long a, long long b) {
    long long x = a%P, y = b%P;
    return (x*y + (a/P*y + b/P*x)%P*P)%MOD;
}

void tables() {
    fac[0] = 1;
    for (int i = 1; i < P; ++i) fac[i] = mul(fac[i-1], i);
    // Wilson's theorem gives fac[P-1] = -1 mod P.
    inv[P-1] = MOD-2-fac[P-1];
    for (int i = P-1; i > 0; --i) inv[i-1] = mul(inv[i], i);
    for (int i = 1; i < P; ++i) h[i] = (int)((h[i-1]+fac[i-1]%P*(inv[i]%P))%P);
}

long long choose(long long n, long long k) {
    if (k < 0 || k > n) return 0;
    long long r = n-k, value = 1, correction = 0, carries = 0;
    while (n > 0) {
        int a = (int)(n%P), b = (int)(k%P), c = (int)(r%P);
        n /= P;
        k /= P;
        r /= P;
        carries += n-k-r;
        if (carries >= 2) return 0;
        value = mul(value, mul(fac[a], mul(inv[b],inv[c])));
        correction += n%P*h[a] - k%P*h[b] - r%P*h[c];
    }
    if (carries == 1) return (P-value%P)*P;
    return mul(value, 1+(correction%P+P)%P*P);
}

long long solve(long long n, long long k) {
    tables();
    long long total = 0;
    for (long long j = 0; j <= k/n; ++j) {
        long long m = n*(n-2*j), t = k-n*j;
        long long coeff = choose(m-t,t)+choose(m-t-1,t-1);
        long long term = mul(choose(n,j), coeff%MOD);
        total = (total + (n*j%2 == 1 ? MOD-term : term))%MOD;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000, 1000000000000000) << '\n';
}
