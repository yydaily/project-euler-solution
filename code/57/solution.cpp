#include "../template/bigint.cpp"
#include <iostream>

int main() {
    BigInteger p = 1, q = 1;
    int count = 0;
    for (int i = 0; i < 1000; ++i) {
        // 1 + 1/(1 + p/q) = (p + 2q)/(p + q). This preserves coprimality.
        BigInteger nextQ = p + q;
        p = nextQ + q;
        q = nextQ;

        // The repository's BigInteger stores the decimal digit count.
        if (p.size() > q.size())
            ++count;
    }
    std::cout << count << '\n';
}
