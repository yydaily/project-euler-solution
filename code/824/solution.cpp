#include <iostream>
#include <vector>

constexpr int P = 10000019;
constexpr long long MOD = 1LL*P*P;
std::vector<long long> fac(P);
std::vector<int> h(P);

long long mul(long long a, long long b) {
    long long x = a%P, y = b%P;
    return (x*y + (a/P*y + b/P*x)%P*P)%MOD;
}

void tables() {
    fac[0] = 1;
    for (int i = 1; i < P; ++i) fac[i] = mul(fac[i-1], i);
    // Reflected factorials give both H[i] and H[P-1-i].
    long long wilson = (fac[P-1]+1)/P;
    for (int i = 1; i <= (P-1)/2; ++i) {
        long long pair = mul(fac[i], fac[P-1-i]);
        if (i%2 == 1) pair = MOD-pair;
        h[i] = h[P-1-i] = (int)((wilson + P - (pair+1)/P) % P);
    }
}

long long choose(long long n, long long k) {
    if (k < 0 || k > n) return 0;
    long long r = n-k, value = 1, correction = 0, carries = 0;
    long long wilson = (fac[P-1]+1)/P;
    while (n > 0) {
        int a = (int)(n%P), b = (int)(k%P), c = (int)(r%P);
        n /= P;
        k /= P;
        r /= P;
        carries += n-k-r;
        if (carries >= 2) return 0;
        value = mul(value, mul(fac[a], mul(fac[P-1-b],fac[P-1-c])));
        if ((b+c)%2 == 1) value = MOD-value;
        correction += n%P*h[a] - (k%P+1)*h[b] - (r%P+1)*h[c] + 2*wilson;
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
