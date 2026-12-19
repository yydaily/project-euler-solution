class Solver {
    public static void main(String[] args) {
        int limit = 1005000;
        int[] phi = new int[limit];
        for (int i = 0; i < limit; i++) {
            phi[i] = i;
        }
        for (int p = 2; p < limit; p++) {
            if (phi[p] == p) {
                for (int j = p; j < limit; j += p) {
                    phi[j] -= phi[j] / p;
                }
            }
        }
        long total = 0L;
        for (int n = 1000000; n < limit; n++) {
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
                int difference = phi[m] - phi[n];
                if (difference % a == 0) {
                    long period = (long) (m / a);
                    long k = (((long) (difference / a) * x) % period + period) % period;
                    total += (long) (phi[n]) + (long) n * k;
                }
            }
        }
        System.out.println(total);
    }
}
