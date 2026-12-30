class Solver {
    public static void main(String[] args) {
        final int start = 1000000, limit = 1005000;
        int[] phi = new int[limit-start], rest = new int[limit-start];
        for (int i = 0; i < limit-start; i++) phi[i] = rest[i] = start+i;
        for (int p = 2; p*p < limit; p++) {
            for (int i = (p-start%p)%p; i < limit-start; i += p) {
                if (rest[i]%p != 0) continue;
                phi[i] -= phi[i]/p;
                do { rest[i] /= p; } while (rest[i]%p == 0);
            }
        }
        // At most one prime above the square root can remain.
        for (int i = 0; i < limit-start; i++)
            if (rest[i] > 1) phi[i] -= phi[i]/rest[i];
        long total = 0L;
        for (int n = start; n < limit; n++) {
            for (int m = n + 1; m < limit; m++) {
                int a = n;
                int b = m;
                long x = 1L;
                long y = 0L;
                while (b != 0) {
                    int q = a / b;
                    int remainder = a % b;
                    a = b;
                    b = remainder;
                    long next = x - (long) q * y;
                    x = y;
                    y = next;
                }
                int difference = phi[m-start] - phi[n-start];
                if (difference % a == 0) {
                    long period = (long) (m / a);
                    long k = (((long) (difference / a) * x) % period + period) % period;
                    total += (long) (phi[n-start]) + (long) n * k;
                }
            }
        }
        System.out.println(total);
    }
}
