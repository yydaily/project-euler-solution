class Solver {
    static int sides(int first, int last) {
        int[] phi = new int[last + 1];
        for (int i = 1; i <= last; ++i) phi[i] = i;
        for (int p = 2; p <= last; ++p) {
            if (phi[p] != p) continue;
            for (int j = p; j <= last; j += p) phi[j] -= phi[j] / p;
        }
        int total = 0;
        for (int d = 1; d <= last; ++d) {
            // A reduced denominator contributes once if it divides some polygon size.
            if (last / d > (first - 1) / d) total += phi[d];
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(sides(1864, 1909));
    }
}
