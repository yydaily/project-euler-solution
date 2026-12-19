#include <iostream>
#include <vector>
#include <stdexcept>

long long distance(long long length, int n, int j) {
    int west = 0;
    long long r = 6563116;
    for (int i = 0; i < n; ++i) {
        if (r > 10000000) ++west;
        r = r*r%32745673;
    }

    bool backwards = j <= west;
    int rank = backwards ? west-j+1 : j-west;
    long long x = 0;
    r = 6563116;
    for (int i = 0; i < n; ++i) {
        x += r%1000+1;
        if ((r > 10000000) == backwards && --rank == 0)
            return length-20*j+10+(backwards ? x : -x);
        r = r*r%32745673;
    }
    throw std::invalid_argument("invalid marble index");
}

int main() {
    std::cout << distance(1000000000, 1000001, 500001) << '\n';
}
