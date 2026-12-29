#include <cmath>
#include <iostream>
#include <vector>

struct Counts {
    int one, three;
};

int main() {
    constexpr int n = 50000000 - 1;
    const int root = std::sqrt(n);
    const int last = root + n / (root + 1);
    // Store x directly for x <= root and by its quotient index otherwise.
    auto index = [=](int x) { return x <= root ? x : last + 1 - n / x; };
    std::vector<int> bounds(last + 1);
    std::vector<Counts> counts(last + 1);
    for (int i = 1; i <= last; ++i) {
        int x = i <= root ? i : n / (last + 1 - i);
        bounds[i] = x;
        counts[i] = {(x - 1) / 4, (x + 1) / 4};
    }

    for (int p = 3; p <= root; p += 2) {
        Counts base = counts[p - 1];
        if (counts[p].one == base.one && counts[p].three == base.three)
            continue;
        // Smaller bounds must still hold the counts before sieving by p.
        for (int i = last; bounds[i] >= p * p; --i) {
            Counts q = counts[index(bounds[i] / p)];
            int one = q.one - base.one, three = q.three - base.three;
            counts[i].one -= p % 4 == 1 ? one : three;
            counts[i].three -= p % 4 == 1 ? three : one;
        }
    }

    int count = counts[index(n)].three;
    for (int factor : {4, 16}) {
        Counts c = counts[index(n / factor)];
        count += 1 + c.one + c.three;
    }
    std::cout << count << '\n';
}
