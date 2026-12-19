#include <iostream>
#include <vector>

const int D = 121;
const long long MOD = 1000000000;
using Matrix = std::vector<std::vector<long long>>;
Matrix multiply(const Matrix& a, const Matrix& b) {
    int cols = b[0].size();
    Matrix result(D, std::vector<long long>(cols));
    // Eight products of residues fit in a signed 64-bit accumulator.
    for (int i = 0; i < D; i++) {
        for (int k = 0; k < D; k++) {
            for (int j = 0; j < cols; j++)
                result[i][j] += a[i][k]*b[k][j];
            if (k%8 == 7 || k == D-1)
                for (int j = 0; j < cols; j++) result[i][j] %= MOD;
        }
    }
    return result;
}

long long solve(long long limit) {
    int initial[] = {1,1,1,2,6,14,28,56};
    // The eight-term recurrence comes from the three-stone frontier.
    int coeff[] = {-1,-1,0,1,1,2,-1,2};
    int form[8][8] = {};
    for (int i = 0; i < 7; i++) form[i][i+1] = 1;
    for (int i = 0; i < 8; i++) form[7][i] = coeff[i];

    Matrix mat(D, std::vector<long long>(D)), state(D, std::vector<long long>(1));
    mat[0][0] = mat[0][1] = 1; // accumulate the first cube
    int id[8][8][8];
    int count = 0;
    for (int i = 0; i < 8; i++)
        for (int j = i; j < 8; j++)
            for (int k = j; k < 8; k++) {
                id[i][j][k] = id[i][k][j] = id[j][i][k] = ++count;
                id[j][k][i] = id[k][i][j] = id[k][j][i] = count;
                state[count][0] = initial[i]*initial[j]*initial[k];
            }

    // Expand the product of three linear forms in the cubic basis.
    for (int i = 0; i < 8; i++)
        for (int j = i; j < 8; j++)
            for (int k = j; k < 8; k++) {
                auto& row = mat[id[i][j][k]];
                for (int a = 0; a < 8; a++)
                    for (int b = 0; b < 8; b++)
                        for (int c = 0; c < 8; c++)
                            row[id[a][b][c]] += form[i][a]*form[j][b]*form[k][c];
                for (int col = 1; col < D; col++)
                    if (row[col] < 0) row[col] += MOD;
            }

    for (; limit > 0; limit >>= 1) {
        if ((limit&1) != 0) state = multiply(mat, state);
        if (limit > 1) mat = multiply(mat, mat);
    }
    return state[0][0];
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
