class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long solve(int n) {
        int[][] divisors = new int[n+1][];
        for (int i = 1; i <= n; ++i) {
            int[] list = new int[i];
            int size = 0;
            for (int d = 1; d <= i; ++d) {
                if (i*i%d == 0) {
                    list[size] = d;
                    ++size;
                }
            }
            divisors[i] = java.util.Arrays.copyOf(list, 2*size-1);
            for (int j = size-2; j >= 0; --j)
                divisors[i][2*size-2-j] = i*i/list[j];
        }

        long total = 0;
        for (int a = 2; a < n; ++a) {
            long aa = (long)a*a;
            for (int b = 1; b <= a*(n-a)/(n+a); ++b) {
                long w = (long)a*(a+b), hi = aa-b*b;
                long lo = (w*w-1)/(n*b+w)+1;
                int[] right = divisors[a+b];
                int left = right.length, end = left;
                for (long u : divisors[a]) {
                    if (u > hi) break;
                    // Both endpoints move left as u increases.
                    while (end > 0 && u*right[end-1] > hi) --end;
                    while (left > 0 && u*right[left-1] >= lo) --left;
                    for (int i = left; i < end; ++i) {
                        long v = right[i], d = u*v;
                        if ((aa-d)%b != 0 || gcd(v, aa/u) != 1) continue;
                        long value = w*w/d-w;
                        if (value%b == 0) total += value/b;
                    }
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
