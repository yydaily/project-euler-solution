import java.util.Arrays;
class Solver {
    static long solve(int limit) {
        int[] spf = new int[limit+1];
        for (int p = 3; p <= limit; p += 2)
            if (spf[p] == 0)
                for (int j = p; j <= limit; j += 2*p)
                    if (spf[j] == 0) spf[j] = p;

        long[] odd = new long[256];
        odd[0] = 1;
        long total = 0;
        for (int n = 3; n <= limit; ++n) {
            int used = 1;
            for (int side = 0; side < 2; ++side) {
                int x = n-side;
                while (x%2 == 0) x /= 2;
                while (x > 1) {
                    int p = spf[x], power = 1, size = used;
                    while (x%p == 0) {
                        x /= p;
                        power *= p;
                        for (int i = 0; i < size; ++i) {
                            if (used == odd.length) odd = Arrays.copyOf(odd, 2*used);
                            odd[used++] = odd[i]*power;
                        }
                    }
                }
            }
            long product = 1L*n*(n-1);
            for (int i = 0; i < used; ++i)
                total += Math.max(odd[i], product/odd[i])-n;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1234567));
    }
}
