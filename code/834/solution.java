import java.util.Arrays;
class Solver {
    static long solve(int limit) {
        int[] spf = new int[limit+1];
        for (int p = 3; p <= limit; p += 2)
            if (spf[p] == 0)
                for (int j = p; j <= limit; j += 2*p)
                    if (spf[j] == 0) spf[j] = p;

        long[] odd = new long[256], prev = new long[256];
        odd[0] = prev[0] = 1;
        int count = 1, prevScale = 2;
        long total = 0;
        for (int n = 3; n <= limit; ++n) {
            int x = n, scale = 1, used = 1;
            while (x%2 == 0) {
                x /= 2;
                scale *= 2;
            }
            while (x > 1) {
                int p = spf[x], power = 1, size = used;
                while (x%p == 0) {
                    x /= p;
                    power *= p;
                    if (used+size > odd.length) odd = Arrays.copyOf(odd, 2*used);
                    for (int i = 0; i < size; ++i) odd[used++] = odd[i]*power;
                }
            }

            // Reversing each divisor list complements every prime exponent.
            for (int i = 0; i < count; ++i) {
                long a = prev[i], b = prev[count-1-i]*scale*prevScale;
                for (int j = 0; j < used; ++j)
                    total += Math.max(a*odd[j], b*odd[used-1-j])-n;
            }
            long[] tmp = prev;
            prev = odd;
            odd = tmp;
            count = used;
            prevScale = scale;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1234567));
    }
}
