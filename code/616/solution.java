class Solver {
    static long solve(int size) {
        long limit = (long)size * size;
        boolean[] composite = new boolean[size+65], power = new boolean[size+1];
        for (int p = 2; p*p <= size+64; ++p)
            if (!composite[p])
                for (int i = p*p; i <= size+64; i += p) composite[i] = true;

        long total = 0;
        for (int a = 2; a <= size; ++a) {
            if (power[a]) continue;
            long x = (long)a*a;
            for (int b = 2; x <= limit; ++b) {
                if (x <= size) power[(int)x] = true;
                if (x != 16 && (composite[a] || composite[b])) total += x;
                if (x > limit/a) break;
                x *= a;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
