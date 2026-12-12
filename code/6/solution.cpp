#include <iostream>
using namespace std;

int main() {
    const long long n            = 100;
    const long long total        = n * (n + 1) / 2;
    const long long sumOfSquares = total * (2 * n + 1) / 3;
    cout << total * total - sumOfSquares << '\n';
    return 0;
}
