class Solver {
    static final int D = 8;
    static final long MOD = 1000000000;

    static long[][] multiply(long[][] a, long[][] b) {
        int cols = b[0].length;
        long[][] result = new long[D][cols];
        for (int i = 0; i < D; i++)
            for (int j = 0; j < cols; j++) {
                // Eight products of residues fit in a signed 64-bit accumulator.
                for (int k = 0; k < D; k++) result[i][j] += a[i][k]*b[k][j];
                result[i][j] %= MOD;
            }
        return result;
    }

    // Substitute the last factor and move it to the front.
    static long[][][] substitute(long[][][] coeff, long[][] mat) {
        long[][][] result = new long[D][D][D];
        for (int i = 0; i < D; i++)
            for (int j = 0; j < D; j++)
                for (int r = 0; r < D; r++) {
                    long sum = 0;
                    for (int k = 0; k < D; k++) sum += coeff[i][j][k]*mat[k][r];
                    result[r][i][j] = sum%MOD;
                }
        return result;
    }

    static long solve(long limit) {
        int initial[] = {1,1,1,2,6,14,28,56};
        long[][] step = new long[D][D], mat = new long[D][D];
        for (int i = 0; i < D-1; i++) step[i][i+1] = 1;
        step[7] = new long[]{MOD-1,MOD-1,0,1,1,2,MOD-1,2};
        for (int i = 0; i < D; i++) mat[i][i] = 1;
        long[][][] coeff = new long[D][D][D];

        long bit = 1;
        while (bit <= limit/2) bit <<= 1;
        for (; bit > 0; bit >>= 1) {
            // Two equal blocks contribute P(x) + P(mat*x).
            long[][][] shifted = coeff;
            for (int t = 0; t < 3; t++) shifted = substitute(shifted, mat);
            mat = multiply(mat, mat);
            for (int i = 0; i < D; i++)
                for (int j = 0; j < D; j++)
                    for (int k = 0; k < D; k++) {
                        long sum = coeff[i][j][k]+shifted[i][j][k];
                        if ((limit&bit) != 0) sum += mat[0][i]*mat[0][j]%MOD*mat[0][k];
                        coeff[i][j][k] = sum%MOD;
                    }
            if ((limit&bit) != 0) mat = multiply(step, mat);
        }

        long total = 0;
        for (int i = 0; i < D; i++)
            for (int j = 0; j < D; j++)
                for (int k = 0; k < D; k++)
                    total += coeff[i][j][k]*initial[i]*initial[j]*initial[k];
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
