#include <array>
#include <iostream>
#include <vector>

const int D = 8;
const long long MOD = 1000000000;
using Matrix = std::vector<std::vector<long long>>;
using Cubic = std::array<std::array<std::array<long long, D>, D>, D>;

Matrix multiply(const Matrix& a, const Matrix& b) {
    int cols = b[0].size();
    Matrix result(D, std::vector<long long>(cols));
    for (int i = 0; i < D; i++)
        for (int j = 0; j < cols; j++) {
            // Eight products of residues fit in a signed 64-bit accumulator.
            for (int k = 0; k < D; k++) result[i][j] += a[i][k]*b[k][j];
            result[i][j] %= MOD;
        }
    return result;
}

// Substitute the last factor and move it to the front.
Cubic substitute(const Cubic& coeff, const Matrix& mat) {
    Cubic result{};
    for (int i = 0; i < D; i++)
        for (int j = 0; j < D; j++)
            for (int r = 0; r < D; r++) {
                long long sum = 0;
                for (int k = 0; k < D; k++) sum += coeff[i][j][k]*mat[k][r];
                result[r][i][j] = sum%MOD;
            }
    return result;
}

long long solve(long long limit) {
    int initial[] = {1,1,1,2,6,14,28,56};
    Matrix step(D, std::vector<long long>(D)), mat = step;
    for (int i = 0; i < D-1; i++) step[i][i+1] = 1;
    step[7] = {MOD-1,MOD-1,0,1,1,2,MOD-1,2};
    for (int i = 0; i < D; i++) mat[i][i] = 1;
    Cubic coeff{};

    long long bit = 1;
    while (bit <= limit/2) bit <<= 1;
    for (; bit; bit >>= 1) {
        // Two equal blocks contribute P(x) + P(mat*x).
        Cubic shifted = coeff;
        for (int t = 0; t < 3; t++) shifted = substitute(shifted, mat);
        mat = multiply(mat, mat);
        for (int i = 0; i < D; i++)
            for (int j = 0; j < D; j++)
                for (int k = 0; k < D; k++) {
                    long long sum = coeff[i][j][k]+shifted[i][j][k];
                    if (limit&bit) sum += mat[0][i]*mat[0][j]%MOD*mat[0][k];
                    coeff[i][j][k] = sum%MOD;
                }
        if (limit&bit) mat = multiply(step, mat);
    }

    long long total = 0;
    for (int i = 0; i < D; i++)
        for (int j = 0; j < D; j++)
            for (int k = 0; k < D; k++)
                total += coeff[i][j][k]*initial[i]*initial[j]*initial[k];
    return total%MOD;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
