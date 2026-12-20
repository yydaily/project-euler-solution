#include <iostream>
#include <vector>

using Matrix = std::vector<std::vector<long long>>;
const long long MOD = 1000000007;

Matrix multiply(const Matrix &a, const Matrix &b) {
    int d = a.size();
    Matrix c(d, std::vector<long long>(d));
    for (int i = 0; i < d; ++i)
        for (int k = 0; k < d; ++k)
            for (int j = 0; j < d; ++j)
                c[i][j] = (c[i][j] + a[i][k] * b[k][j]) % MOD;
    return c;
}

Matrix power(Matrix a, long long n) {
    int d = a.size();
    Matrix res(d, std::vector<long long>(d));
    for (int i = 0; i < d; ++i) res[i][i] = 1;
    for (; n > 0; n /= 2) {
        if (n % 2 == 1) res = multiply(res, a);
        a = multiply(a, a);
    }
    return res;
}

long long solve(int digits) {
    Matrix m(27, std::vector<long long>(27));
    for (int i = 0; i < 27; ++i) {
        int a = i/9, b = i/3%3, c = i%3;
        m[i][9*((a+1)%3)+3*b+c] += 4;
        m[i][9*((c+1)%3)+3*a+b] += 3;
        m[i][9*((b+1)%3)+3*c+a] += 3;
    }
    Matrix paths = power(m, digits-1);
    long long total = 0;
    for (int i = 0; i < 27; ++i) {
        int a = i/9, b = i/3%3, c = i%3;
        int twos = (a == 2 ? 1 : 0)+(b == 2 ? 1 : 0)+(c == 2 ? 1 : 0);
        // The first digit has three choices in each residue class.
        if (twos%3 == 0)
            total += 3*(paths[18][i]+paths[12][i]+paths[10][i]);
    }
    return total % MOD;
}

int main() {
    std::cout << solve(100000) << '\n';
}
