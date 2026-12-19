class Solver {
    static long below(long n) {
        long limit = n-1;
        int root = (int)Math.sqrt(limit);
        while ((long)root*root > limit) --root;
        while ((long)(root+1)*(root+1) <= limit) ++root;
        int size = (root+1)/2;
        byte[] mu = new byte[size], coeff = new byte[size];
        java.util.Arrays.fill(mu, (byte)2);
        java.util.Arrays.fill(coeff, (byte)1);
        mu[0] = 1;
        // Index i represents 2*i+1. The value 2 marks an untouched number.
        for (int i = 1; i < size; ++i) {
            if (mu[i] != 2) continue;
            int p = 2*i+1, extra = p%4 == 3 ? 1 : 0;
            for (int j = i; j < size; j += p) {
                int prev = mu[j] == 2 ? 1 : mu[j];
                coeff[j] = (byte)(-coeff[j] + extra*prev);
                mu[j] = (byte)(-prev);
            }
            if ((long)p*p <= root) {
                for (int j = p*p/2; j < size; j += p*p) {
                    coeff[j] = (byte)(extra*mu[j]);
                    mu[j] = 0;
                }
                if ((long)p*p*p <= root)
                    for (int j = p*p*p/2; j < size; j += p*p*p) coeff[j] = 0;
            }
        }
        long total = 0;
        for (int i = 0; i < size; ++i) {
            if (coeff[i] == 0) continue;
            long d = 2*i+1;
            total += coeff[i]*((limit/(d*d)+3)/4);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(below(10000000000000000L));
    }
}
