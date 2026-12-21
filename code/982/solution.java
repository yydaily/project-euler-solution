class Solver {
    static final int M = 189, N = 77, RHS = M+N;
    static final double EPS = 1e-10;
    static double[][] tab = new double[M+1][RHS+1];

    static double maximise() {
        int[] basis = new int[M];
        for (int i = 0; i < M; ++i) {
            basis[i] = N+i;
            tab[i][N+i] = 1;
        }
        while (true) {
            int col = 0;
            while (col < RHS && tab[M][col] >= -EPS) ++col;
            if (col == RHS) return tab[M][RHS];
            int row = -1;
            double best = 1e100;
            for (int i = 0; i < M; ++i) {
                if (tab[i][col] <= EPS) continue;
                double ratio = tab[i][RHS]/tab[i][col];
                if (row < 0 || ratio < best-EPS || (ratio <= best+EPS && basis[i] < basis[row])) {
                    row = i;
                    best = ratio;
                }
            }
            basis[row] = col;
            double pivot = tab[row][col];
            for (int j = 0; j <= RHS; ++j) tab[row][j] /= pivot;
            for (int i = 0; i <= M; ++i) {
                double factor = tab[i][col];
                if (i == row || (factor > -EPS && factor < EPS)) continue;
                for (int j = 0; j <= RHS; ++j) tab[i][j] -= factor*tab[row][j];
            }
        }
    }

    static int pairId(int a, int b) {
        return b*(b-1)/2 + a-1;
    }

    static void add(int row, int id, int a, int b, int hidden) {
        tab[row][id] = 1;
        tab[row][pairId(a,b)] = b-hidden;
        tab[row][RHS] = b;
    }

    static double solve() {
        for (int j = 0; j < 21; ++j) {
            tab[j][j] = 1;
            tab[j][RHS] = 1;
        }
        int row = 21, id = 21;
        for (int a = 1; a <= 6; ++a) {
            for (int b = a; b <= 6; ++b) {
                for (int c = b; c <= 6; ++c) {
                    tab[M][id] = a == c ? -1 : (a == b || b == c ? -3 : -6);
                    add(row++,id,b,c,a);
                    add(row++,id,a,c,b);
                    add(row++,id,a,b,c);
                    ++id;
                }
            }
        }
        return maximise()/216;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.6f%n", solve());
    }
}
