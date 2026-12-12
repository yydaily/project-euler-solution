#include <iostream>
using namespace std;

int main() {
    // Every third Fibonacci number is even: F(n+6) = 4*F(n+3) + F(n).
    int previous = 0, even = 2;
    int sum = 0;
    while (even <= 4000000) {
        sum += even;
        int next = 4 * even + previous;
        previous = even;
        even = next;
    }
    cout << sum << '\n';
    return 0;
}
