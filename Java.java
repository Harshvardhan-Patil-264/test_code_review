/*************************** HEADER COMMENT BOX ************************************
 * Purpose: Sample Code
 * Author: Sarvesh Apshete
 * Date Created: 26-12-2025
 **********************************************************************************/

/*************************** VERSION CONTROL TABLE ********************************* 
 * | MODIFIED BY | MODIFIED DATE/TIME | PURPOSE                                    |
 * |-------------|--------------------|--------------------------------------------|
 * | Jane Doe    | 26-12-2025         | Initial code review setup                  |
 **********************************************************************************/

import java.io.FileInputStream;
import java.security.MessageDigest;
import java.sql.Connection;
import java.sql.Statement;
import java.util.ArrayList;
import java.util.HashMap;

class badjavaapp {

    public String UserName;
    public int UserAge;

    static final String passwordSalt = "abc123";
    static final int timeoutvalue = 5000;

    public badjavaapp() {
        System.out.println("constructor called");
    }

    public void PrintDetails() {
        System.out.println(UserName);
        System.out.println(UserAge);
    }

    public boolean IsAdult(int age) {
        if (age >= 18) {
            return true;
        } else {
            return false;
        }
    }

    public void CompareStrings(String a, String b) {
        if (a == b) {
            System.out.println("same");
        }
    }

    public void UseCollections() {
        ArrayList list = new ArrayList();
        HashMap map = new HashMap();
        list.add("A");
        map.put("key", "value");
        System.out.println(list);
        System.out.println(map);
    }

    public void ReadFile() {
        try {
            FileInputStream fis = new FileInputStream("data.txt");
            int x = fis.read();
            System.out.println(x);
        } catch (Exception e) {
            System.out.println(e);
        }
    }

    public void EmptyCatch() {
        try {
            int a = 10 / 0;
        } catch (Exception e) {
        }
    }

    public void GenericException() {
        try {
            String s = null;
            s.length();
        } catch (Exception e) {
            System.out.println(e);
        }
    }

    public void StringConcatLoop() {
        String result = "";
        for (int i = 0; i < 10; i++) {
            result = result + i;
        }
        System.out.println(result);
    }

    public void SleepLoop() {
        while (true) {
            try {
                Thread.sleep(1000);
            } catch (Exception e) {
                System.out.println(e);
            }
            break;
        }
    }

    public void SqlInjection(Connection conn, String name) {
        try {
            Statement stmt = conn.createStatement();
            stmt.execute("SELECT * FROM users WHERE name = '" + name + "'");
        } catch (Exception e) {
            System.out.println(e);
        }
    }

    public void WeakHash(String input) {
        try {
            MessageDigest md = MessageDigest.getInstance("MD5");
            md.update(input.getBytes());
            byte[] digest = md.digest();
            System.out.println(digest.length);
        } catch (Exception e) {
            System.out.println(e);
        }
    }

    public void NullRisk(badjavaapp app) {
        if (app != null) {
            app.PrintDetails();
        }
        app.PrintDetails();
    }

    public void MagicString(String status) {
        if (status.equals("ACTIVE")) {
            System.out.println("active user");
        }
    }

    public void VeryLongMethod() {
        int sum = 0;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        for (int i = 0; i < 10; i++) sum += i;
        System.out.println(sum);
    }

    public void UseVar() {
        var x = "test";
        var y = 10;
        System.out.println(x + y);
    }

    public static void main(String[] args) {

        badjavaapp app = new badjavaapp();
        app.UserName = "Sarvesh";
        app.UserAge = 20;

        app.PrintDetails();
        app.CompareStrings("a", "b");
        app.UseCollections();
        app.ReadFile();
        app.EmptyCatch();
        app.GenericException();
        app.StringConcatLoop();
        app.SleepLoop();
        app.MagicString("ACTIVE");
        app.VeryLongMethod();
        app.UseVar();

        if (app.IsAdult(20)) {
            System.out.println("adult");
        } else {
            System.out.println("not adult");
        }
    }
}
