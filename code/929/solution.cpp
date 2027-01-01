#include <iostream>
#include <vector>
using Int = long long;
using Vec = std::vector<Int>;

constexpr Int MOD = 1111124111, P = 998244353, Q = 1004535809, R = 469762049;

Int power(Int a, Int e, Int p) {
    Int result = 1;
    while (e > 0) {
        if (e%2 == 1) result = result*a % p;
        a = a*a % p;
        e /= 2;
    }
    return result;
}

void transform(Vec& a, Int p, bool inverse) {
    int size = (int)a.size();
    for (int i = 1, j = 0; i < size; ++i) {
        int bit = size/2;
        while ((j & bit) != 0) {
            j ^= bit;
            bit /= 2;
        }
        j ^= bit;
        if (i < j) {
            Int temp = a[i];
            a[i] = a[j];
            a[j] = temp;
        }
    }
    for (int half = 1; half < size; half *= 2) {
        Int step = (p-1)/(2*half);
        Int root = power(3, inverse ? p-1-step : step, p);
        for (int i = 0; i < size; i += 2*half) {
            Int w = 1;
            for (int j = i; j < i+half; ++j) {
                Int x = a[j], y = a[j+half]*w % p;
                a[j] = x+y >= p ? x+y-p : x+y;
                a[j+half] = x < y ? x-y+p : x-y;
                w = w*root % p;
            }
        }
    }
    if (inverse) {
        Int scale = power(size, p-2, p);
        for (int i = 0; i < size; ++i) a[i] = a[i]*scale % p;
    }
}

// Return one half of the cyclic convolution of length 2*m.
Vec product(const Vec& a, const Vec& b, int m, int start) {
    std::vector<Vec> residues(3, Vec(m));
    Int primes[] = {P, Q, R};
    for (int j = 0; j < 3; ++j) {
        Int p = primes[j];
        Vec x(2*m), y(2*m);
        for (int i = 0; i < (int)a.size() && i < 2*m; ++i) x[i] = a[i] % p;
        for (int i = 0; i < m; ++i) y[i] = b[i] % p;
        transform(x, p, false);
        transform(y, p, false);
        for (int i = 0; i < 2*m; ++i) x[i] = x[i]*y[i] % p;
        transform(x, p, true);
        for (int i = 0; i < m; ++i) residues[j][i] = x[start+i];
    }
    Int invP = power(P, Q-2, Q), invPQ = power(P*Q % R, R-2, R);
    Vec result(m);
    for (int i = 0; i < m; ++i) {
        Int x = residues[0][i], y = residues[1][i], z = residues[2][i];
        Int t = (y-x+Q)*invP % Q;
        Int pair = x+P*t;
        Int u = (z-pair%R+R)*invPQ % R;
        result[i] = (pair+(P*Q % MOD)*u) % MOD;
    }
    return result;
}

long long solve(int n) {
    int size = 1;
    while (size <= n) size *= 2;
    Vec coeff(size), f(size);
    Int prev = 0, term = 1;
    for (int k = 1; k <= n; ++k) {
        for (int j = k; j <= n; j += k) coeff[j] += term;
        Int next = (prev-term+MOD) % MOD;
        prev = term;
        term = next;
    }
    for (int i = 1; i <= n; ++i) coeff[i] %= MOD;

    // Extend the inverse of 1-coeff from m to 2*m terms.
    f[0] = 1;
    for (int m = 1; m < size; m *= 2) {
        Vec residual = product(coeff, f, m, m);
        Vec high = product(residual, f, m, 0);
        for (int i = 0; i < m; ++i) f[m+i] = high[i];
    }
    return f[n];
}

int main() {
    std::cout << solve(100000) << '\n';
}
