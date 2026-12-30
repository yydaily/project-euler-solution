class Solver {
    static long below(long n) {
        long limit = n-1;
        int root = (int)Math.sqrt(limit);
        while ((long)root*root > limit) --root;
        while ((long)(root+1)*(root+1) <= limit) ++root;
        int bound = (int)Math.sqrt(root);
        boolean[] composite = new boolean[bound+1];
        for (int p = 3; p <= bound; p += 2)
            if (!composite[p])
                for (int j = p*p; j <= bound; j += 2*p) composite[j] = true;

        final int block = 1 << 16;
        int size = (root+1)/2;
        byte[] mu = new byte[block], coeff = new byte[block];
        int[] product = new int[block];
        long total = 0;
        for (int lo = 0; lo < size; lo += block) {
            int length = Math.min(block, size-lo);
            for (int j = 0; j < length; j++) product[j] = mu[j] = coeff[j] = 1;
            // A local index j represents the odd number 2*(lo+j)+1.
            for (int p = 3; p <= bound; p += 2) {
                if (composite[p]) continue;
                int extra = p%4 == 3 ? 1 : 0;
                for (int j = (p/2+p-lo%p)%p; j < length; j += p) {
                    product[j] *= p;
                    coeff[j] = (byte)(-coeff[j]+extra*mu[j]);
                    mu[j] = (byte)-mu[j];
                }
                int square = p*p;
                for (int j = (square/2+square-lo%square)%square; j < length; j += square) {
                    product[j] *= p;
                    coeff[j] = (byte)(extra*mu[j]);
                    mu[j] = 0;
                }
                if ((long)square*p <= root) {
                    int cube = square*p;
                    for (int j = (cube/2+cube-lo%cube)%cube; j < length; j += cube)
                        coeff[j] = 0;
                }
            }

            for (int j = 0; j < length; j++) {
                long d = 2*(lo+j)+1;
                int value = coeff[j];
                // Unless both coefficients vanished, at most one prime is missing.
                if (product[j] != d)
                    value = -value + ((d/product[j])%4 == 3 ? mu[j] : 0);
                if (value != 0) total += value*((limit/(d*d)+3)/4);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(below(10000000000000000L));
    }
}
