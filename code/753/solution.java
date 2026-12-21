class Solver {
    static long solve(int limit) {
        boolean[] composite = new boolean[limit];
        for (int p = 2; p*p < limit; ++p)
            if (!composite[p])
                for (int j = p*p; j < limit; j += p) composite[j] = true;

        long total = 0;
        for (int p = 2; p < limit; ++p)
            if (!composite[p]) total += (long)(p-1)*(p-2);

        for (int b = 1; 27*b*b < 4*limit; ++b) {
            int t = 27*b*b;
            for (int a = 2 - b%2; a*a + t < 4*limit; a += 2) {
                int p = (a*a + t)/4;
                if (a % 3 == 0 || composite[p]) continue;
                int trace = a % 3 == 1 ? a : -a;
                total += (long)(trace-6)*(p-1);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(6000000));
    }
}
