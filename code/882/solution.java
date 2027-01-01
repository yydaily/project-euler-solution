class Solver {
    static long weighted(int x, int v, int unit, int n) {
        long total = (long)x*v;
        if (x <= n/2) {
            // Append a zero or a one to the binary representation of x.
            total += weighted(2*x, Math.max(v/2, v-unit), unit, n);
            if (2*x < n) total += weighted(2*x+1, v+unit, unit, n);
        }
        return total;
    }

    static long solve(int n) {
        if (n == 0) return 0;
        int unit = 1;
        while (unit <= n) unit *= 2;
        long total = weighted(1, unit, unit, n);
        return (total + unit - 1) / unit;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
